package api

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/danielgtaylor/huma/v2/humatest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPing(t *testing.T) {
	t.Run("responds with pong", func(t *testing.T) {
		_, api := humatest.New(t)

		s := &server{}
		s.RegisterPing(api)

		resp := api.Get("/api/ping")
		require.Equal(t, http.StatusOK, resp.Code)

		var body PingResponseBody
		require.NoError(t, json.Unmarshal(resp.Body.Bytes(), &body))
		assert.Equal(t, "pong", body.Message)
	})
}
