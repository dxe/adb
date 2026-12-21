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
	serve := func(method, origin string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, "/international", nil)
		req.Header.Set("Origin", origin)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}

	for _, origin := range []string{
		"https://www.directactioneverywhere.com",
		"https://pr-284.preview.directactioneverywhere.com",
	} {
		t.Run("allows "+origin, func(t *testing.T) {
			rec := serve(http.MethodOptions, origin)
			require.Equal(t, http.StatusNoContent, rec.Code)
			require.Equal(t, origin, rec.Header().Get("Access-Control-Allow-Origin"))
			require.Equal(t, "POST", rec.Header().Get("Access-Control-Allow-Methods"))
			require.Equal(t, "Content-Type", rec.Header().Get("Access-Control-Allow-Headers"))
			require.Equal(t, "Origin", rec.Header().Get("Vary"))
			require.Empty(t, rec.Header().Get("Access-Control-Allow-Credentials"))

			// Error responses must be readable too.
			rec = serve(http.MethodPost, origin)
			require.Equal(t, http.StatusBadRequest, rec.Code)
			require.Equal(t, origin, rec.Header().Get("Access-Control-Allow-Origin"))
		})
	}

	for _, origin := range []string{
		"",
		"https://example.com",
		"http://www.directactioneverywhere.com",
		"https://www.directactioneverywhere.com.example.com",
		"https://pr-1.preview.directactioneverywhere.com.example.com",
		"https://evilpreview.directactioneverywhere.com",
		"https://wwwxdirectactioneverywhere.com",
	} {
		t.Run("does not allow "+origin, func(t *testing.T) {
			require.Empty(t, serve(http.MethodOptions, origin).Header().Get("Access-Control-Allow-Origin"))
			require.Empty(t, serve(http.MethodPost, origin).Header().Get("Access-Control-Allow-Origin"))
		})
	}
}
