package httpapi

import (
	"bytes"
	"fmt"
	"net/http"
	"strings"
)

// JSONErrors turns ServeMux text 404/405 into the OpenAPI Error schema.
// Handlers that already write JSON keep their body, including story_not_found.
func JSONErrors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec := &statusCapture{ResponseWriter: w}
		next.ServeHTTP(rec, r)
		rec.finish()
	})
}

type statusCapture struct {
	http.ResponseWriter
	status      int
	wroteHeader bool
	passthrough bool
	buf         bytes.Buffer
}

func (c *statusCapture) WriteHeader(status int) {
	if c.wroteHeader {
		return
	}
	c.status = status
	c.wroteHeader = true
	if status != http.StatusNotFound && status != http.StatusMethodNotAllowed {
		c.passthrough = true
		c.ResponseWriter.WriteHeader(status)
	}
}

func (c *statusCapture) Write(p []byte) (int, error) {
	if !c.wroteHeader {
		c.WriteHeader(http.StatusOK)
	}
	if c.passthrough {
		n, err := c.ResponseWriter.Write(p)
		if err != nil {
			return n, fmt.Errorf("write response: %w", err)
		}
		return n, nil
	}
	n, err := c.buf.Write(p)
	if err != nil {
		return n, fmt.Errorf("buffer error body: %w", err)
	}
	return n, nil
}

func (c *statusCapture) finish() {
	if !c.wroteHeader || c.passthrough {
		return
	}
	if isJSON(c.Header().Get("Content-Type")) {
		c.ResponseWriter.WriteHeader(c.status)
		_, _ = c.ResponseWriter.Write(c.buf.Bytes())
		return
	}
	code, msg := "not_found", "not found"
	if c.status == http.StatusMethodNotAllowed {
		code, msg = "method_not_allowed", "method not allowed"
	}
	writeError(c.ResponseWriter, c.status, code, msg)
}

func isJSON(contentType string) bool {
	return strings.HasPrefix(contentType, "application/json")
}
