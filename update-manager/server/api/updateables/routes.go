package updateables

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"
)

// Register adds the updateables endpoints to the API.
func Register(api huma.API, svc Service) {
	huma.Register(api, huma.Operation{
		Method:      http.MethodGet,
		OperationID: "list-updateables",
		Path:        "/api/updateables",
		Summary:     "List update entities",
	}, list(svc))

	huma.Register(api, huma.Operation{
		Method:        http.MethodPost,
		OperationID:   "install-updateable",
		Path:          "/api/updateables/{entityId}/install",
		Summary:       "Install an update now",
		Description:   "Starts the update immediately, ignoring the install style, soak and the maintenance window. Returns once Home Assistant accepted the request.",
		DefaultStatus: http.StatusAccepted,
	}, install(svc))
}
