package telemetry

import (
	"net/http"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

// HTTPHandler traces requests except GET and HEAD /ping. Docker healthchecks
// hit /ping on every interval; those spans would drown the useful ones.
func HTTPHandler(operation string, next http.Handler) http.Handler {
	return otelhttp.NewHandler(next, operation, otelhttp.WithFilter(traceHTTP))
}

func traceHTTP(r *http.Request) bool {
	if r.URL.Path != "/ping" {
		return true
	}
	return r.Method != http.MethodGet && r.Method != http.MethodHead
}
