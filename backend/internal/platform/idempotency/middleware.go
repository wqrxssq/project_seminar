package idempotency

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

// UserIDFunc returns the caller scope for the storage key. Empty is valid for public routes.
type UserIDFunc func(context.Context) string

// Middleware replays a stored response for the same Idempotency-Key and body.
// GET and requests without the header pass through: OpenAPI bind still rejects a missing required key.
func Middleware(store Store, userID UserIDFunc, next http.Handler) http.Handler {
	if userID == nil {
		userID = func(context.Context) string { return "" }
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if store == nil || !Unsafe(r.Method) {
			next.ServeHTTP(w, r)
			return
		}
		rawKey := r.Header.Get(Header)
		if rawKey == "" {
			next.ServeHTTP(w, r)
			return
		}
		if !validKey(rawKey) {
			writeError(w, http.StatusBadRequest, "bad_request", "invalid Idempotency-Key")
			return
		}

		body, err := readBody(r)
		if err != nil {
			writeError(w, http.StatusBadRequest, "bad_request", "request body too large")
			return
		}

		fingerprint := Fingerprint(r.Method, r.URL.Path, r.URL.RawQuery, body)
		slot := StorageKey(userID(r.Context()), rawKey)

		rec, claimed, err := claim(r.Context(), store, slot, fingerprint)
		if err != nil {
			writeError(w, http.StatusServiceUnavailable, "unavailable", "idempotency store unavailable")
			return
		}
		if !claimed {
			serveExisting(w, rec, fingerprint)
			return
		}

		captured := &responseCapture{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(captured, r)
		if err := persist(r.Context(), store, slot, fingerprint, captured); err != nil {
			// The handler already ran; a retry must not observe a stuck in-progress slot.
			_ = store.Delete(r.Context(), slot)
		}
		captured.flush()
	})
}

func claim(ctx context.Context, store Store, slot, fingerprint string) (Record, bool, error) {
	for range 3 {
		err := store.Create(ctx, slot, inProgress(fingerprint))
		if err == nil {
			return Record{}, true, nil
		}
		if !errors.Is(err, ErrKeyExists) {
			return Record{}, false, err
		}
		rec, getErr := store.Get(ctx, slot)
		if errors.Is(getErr, ErrNotFound) {
			continue
		}
		if getErr != nil {
			return Record{}, false, getErr
		}
		return rec, false, nil
	}
	return Record{}, false, errors.New("idempotency claim raced")
}

func persist(ctx context.Context, store Store, slot, fingerprint string, captured *responseCapture) error {
	if !cacheable(captured.status) {
		return store.Delete(ctx, slot)
	}
	return store.Put(ctx, slot, finished(fingerprint, captured.status, captured.Header().Get("Content-Type"), captured.buf.Bytes()))
}

func serveExisting(w http.ResponseWriter, rec Record, fingerprint string) {
	if rec.Fingerprint != fingerprint {
		writeError(w, http.StatusUnprocessableEntity, "idempotency_key_reused", "Idempotency-Key reused with a different body")
		return
	}
	if rec.State != stateDone {
		writeError(w, http.StatusConflict, "idempotency_in_progress", "a request with this Idempotency-Key is still in progress")
		return
	}
	if rec.ContentType != "" {
		w.Header().Set("Content-Type", rec.ContentType)
	}
	w.WriteHeader(rec.Status)
	_, _ = w.Write(rec.Body)
}

func readBody(r *http.Request) ([]byte, error) {
	if r.Body == nil {
		return nil, nil
	}
	defer func() { _ = r.Body.Close() }()
	limited := io.LimitReader(r.Body, MaxBodyBytes+1)
	body, err := io.ReadAll(limited)
	if err != nil {
		return nil, fmt.Errorf("read body: %w", err)
	}
	if len(body) > MaxBodyBytes {
		return nil, errors.New("body too large")
	}
	r.Body = io.NopCloser(bytes.NewReader(body))
	r.ContentLength = int64(len(body))
	return body, nil
}

type responseCapture struct {
	http.ResponseWriter
	status      int
	wroteHeader bool
	buf         bytes.Buffer
}

func (c *responseCapture) WriteHeader(status int) {
	if c.wroteHeader {
		return
	}
	c.status = status
	c.wroteHeader = true
}

func (c *responseCapture) Write(p []byte) (int, error) {
	if !c.wroteHeader {
		c.WriteHeader(http.StatusOK)
	}
	n, err := c.buf.Write(p)
	if err != nil {
		return n, fmt.Errorf("capture response: %w", err)
	}
	return n, nil
}

func (c *responseCapture) flush() {
	if !c.wroteHeader {
		c.WriteHeader(http.StatusOK)
	}
	c.ResponseWriter.WriteHeader(c.status)
	_, _ = c.ResponseWriter.Write(c.buf.Bytes())
}

func writeError(w http.ResponseWriter, status int, code, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"error": map[string]string{"code": code, "message": msg},
	})
}
