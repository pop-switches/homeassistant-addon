package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humachi"
	"github.com/danielgtaylor/huma/v2/humacli"
	"github.com/go-chi/chi/v5"
	"github.com/spf13/cobra"

	"github.com/pop-switches/homeassistant-addon/smart-switches/api/middleware"
	"github.com/pop-switches/homeassistant-addon/smart-switches/firmware"
	"github.com/pop-switches/homeassistant-addon/smart-switches/homeassistant"
	"github.com/pop-switches/homeassistant-addon/smart-switches/options"
	"github.com/pop-switches/homeassistant-addon/smart-switches/ota"
	"github.com/pop-switches/homeassistant-addon/smart-switches/store"
	"github.com/pop-switches/homeassistant-addon/smart-switches/util"
)

const (
	envSupervisorToken = "SUPERVISOR_TOKEN"
	envLocal           = "LOCAL"
	envPort            = "PORT"
	envDatabaseFile    = "SWITCHES_DB"
	envFirmwareDir     = "FIRMWARE_DIR"
	envOptionsFile     = "ADDON_OPTIONS"

	defaultServerPort   = "8124"
	defaultDatabaseFile = "/data/smart-switches.db"
	defaultFirmwareDir  = "/data/firmware"
	defaultOptionsFile  = "/data/options.json"
)

type server struct {
	humacli.CLI
	router *chi.Mux
	ha     homeassistant.API

	store store.Store

	mExecutables sync.Mutex
	executables  homeassistant.Executables

	scripts []string

	// releases knows the latest firmware releases; updater pushes them to
	// devices (ARCH-005)
	releases firmware.Source
	updater  ota.Updater

	// now overrides the clock in tests; nil means time.Now.
	now func() time.Time
}

func (s *server) onStart() {
	fmt.Println("Starting up...")

	ctx := context.Background()

	db, err := store.Open(ctx, util.GetEnv(envDatabaseFile, defaultDatabaseFile))
	if err != nil {
		fmt.Printf("Failed to open database: %v\n", err.Error())
		os.Exit(1)
	}

	s.store = db

	opts, err := options.Load(util.GetEnv(envOptionsFile, defaultOptionsFile))
	if err != nil {
		fmt.Printf("Failed to read add-on options: %v\n", err.Error())
	}

	checker := firmware.NewChecker(
		util.GetEnv(envFirmwareDir, defaultFirmwareDir),
		func() string { return opts.GitHubToken },
	)
	s.releases = checker
	s.updater = ota.NewOrchestrator(checker, ota.NewClient(func() string { return opts.OTAKey }))

	// Only detects new releases; nothing is installed without the user
	go checker.Run(ctx, firmware.DefaultInterval)

	s.executables, err = s.ha.ListExecutables()

	if err != nil {
		fmt.Printf("Home assistant service call failed: %v\n", err.Error())
	}

	addonInfo, err := s.ha.GetAddOnInfo("self")
	if err != nil {
		fmt.Printf("Failed to fetch add-on info: %v\n", err.Error())
	} else {
		fmt.Printf("Add-on info: %v\n", addonInfo)
	}

	port := util.GetEnv(envPort, defaultServerPort)

	fmt.Printf("Starting server on port %v...\n", port)
	http.ListenAndServe(fmt.Sprintf(":%s", port), s.router)
}

func NewServer() humacli.CLI {
	supervisorToken := os.Getenv(envSupervisorToken)

	s := &server{}

	var api huma.API

	s.CLI = humacli.New(func(hooks humacli.Hooks, o *struct{}) {
		s.ha = homeassistant.NewAPI(homeassistant.APIConfig{
			SupervisorToken: supervisorToken,
		})

		// Create a new router & API.
		s.router = chi.NewMux()

		s.router.Use(AllowCORS)
		s.router.Use(SiteMiddleware(os.Getenv(envLocal) == "true"))

		cfg := huma.DefaultConfig("Smart Switches", "")
		cfg.DocsPath = "/api/docs"
		cfg.SchemasPath = "/api/schemas"
		cfg.OpenAPIPath = "/api/openapi"

		cfg.Servers = []*huma.Server{
			{
				URL:         "",
				Description: "Site",
			},
		}

		api = humachi.New(
			s.router,
			cfg,
		)

		api.UseMiddleware(middleware.Logger)

		huma.AutoRegister(api, s)

		hooks.OnStart(s.onStart)
	})

	// Add a command to print out the OpenAPI doc without starting the server.
	s.CLI.Root().AddCommand(&cobra.Command{
		Use:   "get-openapi",
		Short: "Dump OpenAPI to stdout",
		Long:  "Generate the OpenAPI spec and dump it to stdout without starting the server. Redirect the output to save to a file.",
		Run: func(cmd *cobra.Command, args []string) {
			b, _ := json.MarshalIndent(api.OpenAPI(), "", "  ")
			fmt.Println(string(b))
		}},
	)

	return s
}
