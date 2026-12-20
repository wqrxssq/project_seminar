package httpapi

import (
	"context"
	"net/http"
	"strings"
)

// TokenParser verifies a compact access JWT and returns its subject.
type TokenParser interface {
	Parse(raw string) (userID string, err error)
}

type userIDKey struct{}

// UserIDFromContext returns the access-token subject stored by RequireAccessToken.
func UserIDFromContext(ctx context.Context) string {
	id, _ := ctx.Value(userIDKey{}).(string)
	return id
}

// RequireAccessToken rejects protected requests that lack a valid bearer JWT.
// Public OpenAPI auth posts stay open: phone login is still unimplemented.
func RequireAccessToken(parser TokenParser, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if publicRoute(r) {
			next.ServeHTTP(w, r)
			return
		}
		raw, ok := bearerToken(r.Header.Get("Authorization"))
		if !ok {
			writeUnauthorized(w)
			return
		}
		userID, err := parser.Parse(raw)
		if err != nil {
			writeUnauthorized(w)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), userIDKey{}, userID)))
	})
}

func publicRoute(r *http.Request) bool {
	if r.Method != http.MethodPost {
		return false
	}
	switch r.URL.Path {
	case "/v1/auth/codes", "/v1/auth/sessions", "/v1/auth/sessions/refresh":
		return true
	default:
		return false
	}
}

func bearerToken(header string) (string, bool) {
	const prefix = "Bearer "
	if !strings.HasPrefix(header, prefix) {
		return "", false
	}
	raw := strings.TrimSpace(header[len(prefix):])
	if raw == "" {
		return "", false
	}
	return raw, true
}

func writeUnauthorized(w http.ResponseWriter) {
	writeError(w, http.StatusUnauthorized, "unauthorized", "missing or invalid access token")
}
