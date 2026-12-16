package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humachi"
	"github.com/danielgtaylor/huma/v2/humacli"
	"github.com/go-chi/chi/v5"
	"github.com/spf13/cobra"

	"github.com/lucaspopp0/hass-update-manager/update-manager/api/updateconfigs"
	"github.com/lucaspopp0/hass-update-manager/update-manager/store"
	"github.com/lucaspopp0/hass-update-manager/update-manager/updatemanager"
	"github.com/lucaspopp0/hass-update-manager/update-manager/util"
)

const (
	envLocal = "LOCAL"
	envPort  = "PORT"

	defaultServerPort = "8124"
)

type server struct {
	humacli.CLI
	router  *chi.Mux
	manager updatemanager.Manager
	store   store.Store

	// notifier is told when configuration changes (may be nil)
	notifier updateconfigs.Notifier

	// onRun is started in the background when the server starts
	onRun func()
}

// NewServer builds the CLI. The default command starts the HTTP server; the
// get-openapi command prints the OpenAPI document without starting anything.
// run, if set, is started in a goroutine alongside the HTTP server.
func NewServer(manager updatemanager.Manager, st store.Store, notifier updateconfigs.Notifier, run func()) humacli.CLI {
	s := &server{manager: manager, store: st, notifier: notifier, onRun: run}

	var api huma.API

	s.CLI = humacli.New(func(hooks humacli.Hooks, o *struct{}) {
		s.router = chi.NewMux()
		s.router.Use(AllowCORS)
		s.router.Use(SiteMiddleware(os.Getenv(envLocal) == "true"))

		cfg := huma.DefaultConfig("Update Manager", "")
		cfg.DocsPath = "/api/docs"
		cfg.SchemasPath = "/api/schemas"
		cfg.OpenAPIPath = "/api/openapi"
		cfg.Servers = []*huma.Server{{URL: "", Description: "Site"}}

		api = humachi.New(s.router, cfg)
		huma.AutoRegister(api, s)

		hooks.OnStart(s.onStart)
	})

	s.CLI.Root().AddCommand(&cobra.Command{
		Use:   "get-openapi",
		Short: "Dump OpenAPI to stdout",
		Long:  "Generate the OpenAPI spec and dump it to stdout without starting the server. Redirect the output to save to a file.",
		Run: func(cmd *cobra.Command, args []string) {
			b, _ := json.MarshalIndent(api.OpenAPI(), "", "  ")
			fmt.Println(string(b))
		},
	})

	return s
}

func (s *server) onStart() {
	if s.onRun != nil {
		go s.onRun()
	}

	port := util.GetEnv(envPort, defaultServerPort)
	fmt.Printf("Starting server on port %v...\n", port)

	if err := http.ListenAndServe(fmt.Sprintf(":%s", port), s.router); err != nil {
		fmt.Println(err.Error())
		os.Exit(1)
	}
}
