package ping

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"
)

// Register adds the ping endpoint to the API.
func Register(api huma.API) {
	huma.Register(api, huma.Operation{
		Method:      http.MethodGet,
		OperationID: "ping",
		Path:        "/api/ping",
		Summary:     "Validate connectivity to the server",
	}, ping)
}
