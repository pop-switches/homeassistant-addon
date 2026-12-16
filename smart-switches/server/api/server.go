package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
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
	"github.com/pop-switches/homeassistant-addon/smart-switches/homeassistant"
	"github.com/pop-switches/homeassistant-addon/smart-switches/store"
	"github.com/pop-switches/homeassistant-addon/smart-switches/util"
)

const (
	envSupervisorToken = "SUPERVISOR_TOKEN"
	envLocal           = "LOCAL"
	envPort            = "PORT"
	envAdminPort       = "ADMIN_PORT"
	envDatabaseFile    = "SWITCHES_DB"

	// Port published to the LAN, serving only the device routes (see surface.go)
	defaultServerPort = "8124"
	// Port used for Home Assistant ingress, serving everything. Never publish it.
	defaultAdminPort    = "8125"
	defaultDatabaseFile = "/data/smart-switches.db"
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

	devicePort := util.GetEnv(envPort, defaultServerPort)
	adminPort := util.GetEnv(envAdminPort, defaultAdminPort)

	if devicePort == adminPort {
		fmt.Printf("%s and %s must differ, both are %s\n", envPort, envAdminPort, devicePort)
		os.Exit(1)
	}

	listeners := []struct {
		name string
		srv  *http.Server
	}{
		{string(surfaceDevice), s.listener(":"+devicePort, surfaceDevice)},
		{string(surfaceAdmin), s.listener(":"+adminPort, surfaceAdmin)},
	}

	errs := make(chan error, len(listeners))

	for _, l := range listeners {
		fmt.Printf("Starting %s listener on %s...\n", l.name, l.srv.Addr)

		go func() { errs <- l.srv.ListenAndServe() }()
	}

	// Either listener stopping is fatal: serving only half of the API is worse than crashing
	fmt.Printf("Server stopped: %v\n", <-errs)
	os.Exit(1)
}

// listener returns an HTTP server for addr that serves the shared router and tags every
// request with the given surface.
func (s *server) listener(addr string, sf surface) *http.Server {
	return &http.Server{
		Addr:    addr,
		Handler: s.router,
		BaseContext: func(net.Listener) context.Context {
			return withSurface(context.Background(), sf)
		},
	}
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

		// First, so the UI, the API docs and every operation are covered
		s.router.Use(RestrictSurface)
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
