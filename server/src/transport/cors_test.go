package transport

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAllowWebsitePost(t *testing.T) {
	h := AllowWebsitePost(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "bad form", http.StatusBadRequest)
	}))

	t.Run("answers the preflight for a JSON POST", func(t *testing.T) {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodOptions, "/international", nil))

		require.Equal(t, http.StatusNoContent, rec.Code)
		require.Equal(t, websiteOrigin, rec.Header().Get("Access-Control-Allow-Origin"))
		require.Equal(t, "POST", rec.Header().Get("Access-Control-Allow-Methods"))
		require.Equal(t, "Content-Type", rec.Header().Get("Access-Control-Allow-Headers"))
		require.Empty(t, rec.Header().Get("Access-Control-Allow-Credentials"))
	})

	t.Run("lets the website read error responses", func(t *testing.T) {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/international", nil))

		require.Equal(t, http.StatusBadRequest, rec.Code)
		require.Equal(t, websiteOrigin, rec.Header().Get("Access-Control-Allow-Origin"))
	})
}
