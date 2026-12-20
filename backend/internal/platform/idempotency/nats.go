package idempotency

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/nats-io/nats.go/jetstream"

	"github.com/wqrxssq/project_seminar/backend/internal/platform/natsx"
)

const (
	// Bucket is the JetStream KV bucket for gateway idempotency records.
	Bucket = "IDEMPOTENCY"
	ttl    = 24 * time.Hour
)

// NATS is a Store backed by a JetStream KV bucket.
type NATS struct {
	kv jetstream.KeyValue
}

var _ Store = (*NATS)(nil)

// OpenNATS opens the shared IDEMPOTENCY bucket. replicas follows NATS_STREAM_REPLICAS.
func OpenNATS(ctx context.Context, conn *natsx.Conn, replicas int) (*NATS, error) {
	if replicas < 1 {
		replicas = 1
	}
	kv, err := conn.OpenKeyValue(ctx, jetstream.KeyValueConfig{
		Bucket:   Bucket,
		History:  1,
		TTL:      ttl,
		Storage:  jetstream.FileStorage,
		Replicas: replicas,
	})
	if err != nil {
		return nil, err
	}
	return &NATS{kv: kv}, nil
}

// Create inserts rec if key is free.
func (s *NATS) Create(ctx context.Context, key string, rec Record) error {
	payload, err := json.Marshal(rec)
	if err != nil {
		return fmt.Errorf("encode idempotency record: %w", err)
	}
	_, err = s.kv.Create(ctx, key, payload)
	if errors.Is(err, jetstream.ErrKeyExists) {
		return ErrKeyExists
	}
	if err != nil {
		return fmt.Errorf("create idempotency key: %w", err)
	}
	return nil
}

// Get returns the stored record.
func (s *NATS) Get(ctx context.Context, key string) (Record, error) {
	entry, err := s.kv.Get(ctx, key)
	if errors.Is(err, jetstream.ErrKeyNotFound) {
		return Record{}, ErrNotFound
	}
	if err != nil {
		return Record{}, fmt.Errorf("get idempotency key: %w", err)
	}
	if entry.Operation() == jetstream.KeyValueDelete || entry.Operation() == jetstream.KeyValuePurge {
		return Record{}, ErrNotFound
	}
	var rec Record
	if err := json.Unmarshal(entry.Value(), &rec); err != nil {
		return Record{}, fmt.Errorf("decode idempotency record: %w", err)
	}
	return rec, nil
}

// Put overwrites key.
func (s *NATS) Put(ctx context.Context, key string, rec Record) error {
	payload, err := json.Marshal(rec)
	if err != nil {
		return fmt.Errorf("encode idempotency record: %w", err)
	}
	if _, err := s.kv.Put(ctx, key, payload); err != nil {
		return fmt.Errorf("put idempotency key: %w", err)
	}
	return nil
}

// Delete removes key. Missing keys are ignored.
func (s *NATS) Delete(ctx context.Context, key string) error {
	err := s.kv.Delete(ctx, key)
	if err == nil || errors.Is(err, jetstream.ErrKeyNotFound) {
		return nil
	}
	return fmt.Errorf("delete idempotency key: %w", err)
}
