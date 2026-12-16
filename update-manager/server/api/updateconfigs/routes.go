package updateconfigs

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/lucaspopp0/hass-update-manager/update-manager/store"
)

const (
	collectionPath = "/api/update-configs"
	itemPath       = "/api/update-configs/{entity_id}"
)

type handlers struct {
	store    store.Store
	notifier Notifier
}

func (h *handlers) notify() {
	if h.notifier != nil {
		h.notifier.Notify()
	}
}

// Register adds all Update Config endpoints to the API.
// notifier may be nil.
func Register(api huma.API, s store.Store, notifier Notifier) {
	h := &handlers{store: s, notifier: notifier}

	huma.Register(api, huma.Operation{
		Method:      http.MethodGet,
		OperationID: "list-update-configs",
		Path:        collectionPath,
		Summary:     "List update configs",
	}, h.list)

	huma.Register(api, huma.Operation{
		Method:        http.MethodPost,
		OperationID:   "create-update-config",
		Path:          collectionPath,
		Summary:       "Create an update config",
		DefaultStatus: http.StatusCreated,
	}, h.create)

	huma.Register(api, huma.Operation{
		Method:      http.MethodGet,
		OperationID: "get-update-config",
		Path:        itemPath,
		Summary:     "Get an update config",
	}, h.get)

	huma.Register(api, huma.Operation{
		Method:      http.MethodPut,
		OperationID: "update-update-config",
		Path:        itemPath,
		Summary:     "Update an update config",
	}, h.update)

	huma.Register(api, huma.Operation{
		Method:        http.MethodDelete,
		OperationID:   "delete-update-config",
		Path:          itemPath,
		Summary:       "Delete an update config",
		DefaultStatus: http.StatusNoContent,
	}, h.del)
}
