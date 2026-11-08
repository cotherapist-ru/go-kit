package consent

import (
	_ "embed"
	"net/http"
)

// ScriptPath is the URL path of the cookie-consent script.
const ScriptPath = "/assets/cookie-consent.js"

//go:embed cookie_consent.js
var scriptJS []byte

// Script serves the embedded cookie-consent script.
// Register it on ScriptPath before a catch-all /assets/* route.
func Script() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		if r.Method == http.MethodHead {
			return
		}
		_, _ = w.Write(scriptJS)
	})
}
