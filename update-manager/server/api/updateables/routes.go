package updateables

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"
)

// Register adds the list-updateables endpoint to the API.
func Register(api huma.API, lister Lister) {
	huma.Register(api, huma.Operation{
		Method:      http.MethodGet,
		OperationID: "list-updateables",
		Path:        "/api/updateables",
		Summary:     "List update entities",
	}, list(lister))
}
