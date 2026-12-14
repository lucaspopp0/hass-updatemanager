package listupdates

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"
)

// Register adds the list-updates endpoint to the API.
func Register(api huma.API, checker Checker) {
	huma.Register(api, huma.Operation{
		Method:      http.MethodGet,
		OperationID: "list-updates",
		Path:        "/api/updates",
		Summary:     "List available updates",
	}, list(checker))
}
