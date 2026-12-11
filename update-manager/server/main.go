package main

import (
	"fmt"
	"os"
	"time"

	"github.com/lucaspopp0/hass-update-manager/update-manager/homeassistant"
	"github.com/lucaspopp0/hass-update-manager/update-manager/openapi"
	"github.com/lucaspopp0/hass-update-manager/update-manager/updatemanager"
	"github.com/lucaspopp0/hass-update-manager/update-manager/util"
)

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "get-openapi":
			doc, err := openapi.Document()
			if err != nil {
				fmt.Fprintln(os.Stderr, err.Error())
				os.Exit(1)
			}

			fmt.Println(string(doc))
			return

		default:
			fmt.Fprintf(os.Stderr, "unknown command %q\n", os.Args[1])
			os.Exit(2)
		}
	}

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

	err := manager.Run()
	if err != nil {
		fmt.Println(err.Error())
	}
}
