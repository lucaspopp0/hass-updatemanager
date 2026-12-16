package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/lucaspopp0/hass-update-manager/update-manager/api"
	"github.com/lucaspopp0/hass-update-manager/update-manager/homeassistant"
	"github.com/lucaspopp0/hass-update-manager/update-manager/store"
	"github.com/lucaspopp0/hass-update-manager/update-manager/updatemanager"
	"github.com/lucaspopp0/hass-update-manager/update-manager/util"
)

func main() {
	// Commands like get-openapi only describe the API and must not touch the
	// database, so the store is left nil for them.
	var st store.Store

	if !(len(os.Args) > 1 && os.Args[1] == "get-openapi") {
		sqlite, err := store.Open(context.Background(), util.GetEnv("DB_PATH", "/data/update-manager.db"))
		if err != nil {
			fmt.Println(err.Error())
			os.Exit(1)
		}
		defer sqlite.Close()

		st = sqlite
	}

	hass := homeassistant.NewAPI(homeassistant.APIConfig{
		SupervisorToken: util.GetEnv("SUPERVISOR_TOKEN", ""),
	})

	manager := updatemanager.NewManager(updatemanager.Config{
		HomeAssistant: hass,
		Store:         st,

		MaintenanceDetails: updatemanager.MaintenanceDetails{
			StartTime: time.Duration(12+5) * time.Hour,
			Duration:  2 * time.Hour,
		},
	})

	scheduler := updatemanager.NewScheduler(updatemanager.SchedulerConfig{
		HomeAssistant: hass,
		Store:         st,
	})

	server := api.NewServer(manager, st, scheduler, func() {
		go scheduler.Run(context.Background())

		if err := manager.Run(context.Background()); err != nil {
			fmt.Println(err.Error())
		}
	})

	server.Run()
}
