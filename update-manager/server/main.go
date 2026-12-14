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
	st, err := store.Open(context.Background(), util.GetEnv("DB_PATH", "/data/update-manager.db"))
	if err != nil {
		fmt.Println(err.Error())
		os.Exit(1)
	}
	defer st.Close()

	hass := homeassistant.NewAPI(homeassistant.APIConfig{
		SupervisorToken: util.GetEnv("SUPERVISOR_TOKEN", ""),
	})

	manager := updatemanager.NewManager(updatemanager.Config{
		HomeAssistant: hass,

		MaintenanceDetails: updatemanager.MaintenanceDetails{
			StartTime: time.Duration(12+5) * time.Hour,
			Duration:  2 * time.Hour,
		},
	})

	server := api.NewServer(manager, st, func() {
		if err := manager.Run(); err != nil {
			fmt.Println(err.Error())
		}
	})

	server.Run()
}
