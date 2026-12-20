// Package idempotency stores Idempotency-Key fingerprints and HTTP responses
// so a retry of the same command can replay the first outcome. The gateway
// has no Postgres of its own (ADR 0010).
package idempotency

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"strings"
)

const (
	// Header is the OpenAPI header that carries the client key.
	Header = "Idempotency-Key"
	// MaxKeyLen matches openapi.yaml.
	MaxKeyLen = 200
	// MaxBodyBytes caps the buffered request and stored response.
	MaxBodyBytes = 1 << 20

	stateInProgress = "in_progress"
	stateDone       = "done"
)

// ErrKeyExists is returned by Store.Create when another caller already owns the key.
var ErrKeyExists = errors.New("idempotency key exists")

// ErrNotFound is returned by Store.Get when the key is missing or expired.
var ErrNotFound = errors.New("idempotency key not found")

// Record is one claimed or completed idempotency slot.
type Record struct {
	Fingerprint string `json:"fingerprint"`
	State       string `json:"state"`
	Status      int    `json:"status,omitempty"`
	ContentType string `json:"content_type,omitempty"`
	Body        []byte `json:"body,omitempty"`
}

// Store is the persistence the HTTP middleware needs.
type Store interface {
	Create(ctx context.Context, key string, rec Record) error
	Get(ctx context.Context, key string) (Record, error)
	Put(ctx context.Context, key string, rec Record) error
	Delete(ctx context.Context, key string) error
}

// Fingerprint hashes method, path, query, and raw body. Header order is ignored.
func Fingerprint(method, path, query string, body []byte) string {
	sum := sha256.New()
	_, _ = sum.Write([]byte(method))
	_, _ = sum.Write([]byte{'\n'})
	_, _ = sum.Write([]byte(path))
	_, _ = sum.Write([]byte{'\n'})
	_, _ = sum.Write([]byte(query))
	_, _ = sum.Write([]byte{'\n'})
	_, _ = sum.Write(body)
	return hex.EncodeToString(sum.Sum(nil))
}

// StorageKey scopes the client key to the caller and hashes it into a KV-safe token.
func StorageKey(userID, idempotencyKey string) string {
	sum := sha256.Sum256([]byte(userID + "\n" + idempotencyKey))
	return hex.EncodeToString(sum[:])
}

// Unsafe reports whether method needs idempotency handling.
func Unsafe(method string) bool {
	switch method {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		return true
	default:
		return false
	}
}

func inProgress(fingerprint string) Record {
	return Record{Fingerprint: fingerprint, State: stateInProgress}
}

func finished(fingerprint string, status int, contentType string, body []byte) Record {
	return Record{
		Fingerprint: fingerprint,
		State:       stateDone,
		Status:      status,
		ContentType: contentType,
		Body:        append([]byte(nil), body...),
	}
}

func cacheable(status int) bool {
	if status == http.StatusNotImplemented {
		return true
	}
	return status > 0 && status < 500
}

func validKey(key string) bool {
	return len(key) >= 1 && len(key) <= MaxKeyLen && strings.TrimSpace(key) != ""
}
