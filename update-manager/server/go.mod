module github.com/lucaspopp0/hass-update-manager/update-manager

go 1.26.10

replace github.com/lucaspopp0/hass-update-manager/update-manager => ./

require (
	github.com/danielgtaylor/huma/v2 v2.41.0
	github.com/go-chi/chi/v5 v5.5.0
	github.com/spf13/cobra v1.10.2
	golang.org/x/sync v0.16.0
)

require (
	github.com/inconshreveable/mousetrap v1.1.0 // indirect
	github.com/spf13/pflag v1.1.0 // indirect
)
