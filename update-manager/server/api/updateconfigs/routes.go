package updateconfigs

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"
)

const (
	collectionPath = "/api/update-configs"
	itemPath       = "/api/update-configs/{entity_id}"
)

// Register adds all Update Config endpoints to the API.
func Register(api huma.API) {
	huma.Register(api, huma.Operation{
		Method: http.MethodGet, OperationID: "listUpdateConfigs",
		Path: collectionPath, Summary: "List update configs",
	}, list)

	huma.Register(api, huma.Operation{
		Method: http.MethodPost, OperationID: "createUpdateConfig",
		Path: collectionPath, Summary: "Create an update config",
		DefaultStatus: http.StatusCreated,
	}, create)

	huma.Register(api, huma.Operation{
		Method: http.MethodGet, OperationID: "getUpdateConfig",
		Path: itemPath, Summary: "Get an update config",
	}, get)

	huma.Register(api, huma.Operation{
		Method: http.MethodPut, OperationID: "updateUpdateConfig",
		Path: itemPath, Summary: "Update an update config",
	}, update)

	huma.Register(api, huma.Operation{
		Method: http.MethodDelete, OperationID: "deleteUpdateConfig",
		Path: itemPath, Summary: "Delete an update config",
		DefaultStatus: http.StatusNoContent,
	}, del)
}
