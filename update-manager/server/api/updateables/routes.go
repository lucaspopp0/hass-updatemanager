package updateables

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"
)

// Register adds the list-updateables endpoint to the API.
func Register(api huma.API, checker Checker) {
	huma.Register(api, huma.Operation{
		Method:      http.MethodGet,
		OperationID: "list-updateables",
		Path:        "/api/updateables",
		Summary:     "List available updates",
	}, list(checker))
}
