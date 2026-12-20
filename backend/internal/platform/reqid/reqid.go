// Package reqid assigns and propagates X-Request-ID. The gateway is the
// public edge, so every HTTP process uses the same helper and gRPC clients
// forward the value in metadata.
package reqid

import (
	"context"
	"net/http"
	"regexp"

	"github.com/google/uuid"
)

// Header is the request and response header that carries the id.
const Header = "X-Request-ID"

// MetadataKey is the gRPC metadata key. Metadata keys are lowercase.
const MetadataKey = "x-request-id"

// validID rejects spaces and control bytes so a client value cannot break logs.
var validID = regexp.MustCompile(`^[A-Za-z0-9._-]{1,128}$`)

type ctxKey struct{}

// New returns a random UUID.
func New() string {
	return uuid.NewString()
}

// Valid reports whether id is safe to echo and to write to logs.
func Valid(id string) bool {
	return validID.MatchString(id)
}

// Choose keeps a well-formed incoming id and otherwise issues a new one.
func Choose(incoming string) string {
	if Valid(incoming) {
		return incoming
	}
	return New()
}

// WithContext stores id on ctx.
func WithContext(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, ctxKey{}, id)
}

// FromContext returns the id stored by Middleware, or empty.
func FromContext(ctx context.Context) string {
	id, _ := ctx.Value(ctxKey{}).(string)
	return id
}

// Middleware ensures every request has an id, echoes it, and stores it on ctx.
func Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := Choose(r.Header.Get(Header))
		w.Header().Set(Header, id)
		next.ServeHTTP(w, r.WithContext(WithContext(r.Context(), id)))
	})
}
