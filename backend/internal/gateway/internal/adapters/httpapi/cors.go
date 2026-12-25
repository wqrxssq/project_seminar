package httpapi

import (
	"net"
	"net/http"
	"net/url"
)

const localWebAllowHeaders = "Authorization, Content-Type, Idempotency-Key, X-Request-ID"

// AllowLocalWeb lets Expo web on localhost call the gateway during agent UI
// checks. Product clients are native apps; other browser origins stay blocked.
func AllowLocalWeb(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if localWebOrigin(origin) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Add("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Headers", localWebAllowHeaders)
			w.Header().Set("Access-Control-Allow-Methods", "GET, HEAD, POST, PUT, PATCH, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Expose-Headers", "X-Request-ID")
		}
		if r.Method == http.MethodOptions && localWebOrigin(origin) {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// Wrap is the gateway HTTP stack outside the mux: local web CORS, then JSON 404/405.
func Wrap(next http.Handler) http.Handler {
	return AllowLocalWeb(JSONErrors(next))
}

func localWebOrigin(origin string) bool {
	parsed, err := url.Parse(origin)
	if err != nil || parsed.Scheme != "http" || parsed.Host == "" {
		return false
	}
	host := parsed.Hostname()
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}
