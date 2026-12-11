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

	"github.com/lucaspopp0/ha-smart-switches/smart-switches/api/middleware"
	"github.com/lucaspopp0/ha-smart-switches/smart-switches/homeassistant"
	"github.com/lucaspopp0/ha-smart-switches/smart-switches/store"
	"github.com/lucaspopp0/ha-smart-switches/smart-switches/util"
)

const (
	envSupervisorToken = "SUPERVISOR_TOKEN"
	envLocal           = "LOCAL"
	envPort            = "PORT"
	envDatabaseFile    = "SWITCHES_DB"
	envLegacyJSON      = "SWITCHES_JSON"

	defaultServerPort   = "8124"
	defaultDatabaseFile = "/data/smart-switches.db"
	defaultLegacyJSON   = "/data/switches_v2.json"
	olderLegacyJSON     = "/data/switches.json"
)

type server struct {
	humacli.CLI
	router *chi.Mux
	ha     homeassistant.API

	store store.Store

	mExecutables sync.Mutex
	executables  homeassistant.Executables

	scripts []string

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

	unmigrated, err := db.UnmigratedLayouts(ctx)
	if err != nil {
		fmt.Printf("Failed to check migrated switches: %v\n", err.Error())
	}

	for _, name := range unmigrated {
		fmt.Printf("Not migrated to switches_v2 (no device uuid known): %s\n", name)
	}

	// One-time import of the pre-SQLite JSON config. A file that exists but
	// cannot be imported is fatal, so it is never silently replaced by an empty
	// config.
	imported, err := db.ImportLegacyJSON(ctx,
		util.GetEnv(envLegacyJSON, defaultLegacyJSON),
		olderLegacyJSON,
	)
	if err != nil {
		fmt.Printf("Failed to import legacy config: %v\n", err.Error())
		os.Exit(1)
	}

	if imported != "" {
		fmt.Printf("Imported legacy config from %s (renamed to %s%s)\n", imported, imported, store.BackupSuffix)
	}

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
