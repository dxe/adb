package transport

import (
	"net/http"
	"regexp"
)

// websiteOrigin matches the public website (dxe/website), whose /join form
// posts to /international, and that repo's PR previews.
var websiteOrigin = regexp.MustCompile(
	`^https://(www|[a-z0-9-]+\.preview)\.directactioneverywhere\.com$`)

// AllowWebsitePost lets the public website's pages POST JSON and read the
// response, including errors. It doesn't allow cookies, and it doesn't reject
// other callers: browsers just won't let other sites' pages do this.
func AllowWebsitePost(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Vary", "Origin")
		if origin := r.Header.Get("Origin"); websiteOrigin.MatchString(origin) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
		}
		if r.Method == http.MethodOptions {
			w.Header().Set("Access-Control-Allow-Methods", "POST")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
			w.WriteHeader(http.StatusNoContent)
			return
		}
		h.ServeHTTP(w, r)
	})
}
