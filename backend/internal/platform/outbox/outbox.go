// Package outbox stores domain events in the same Postgres transaction as
// the fact and publishes them to JetStream from a River worker.
package outbox

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/wqrxssq/project_seminar/backend/internal/platform/natsx"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/postgres"
)

// Event is one fact waiting to leave the service.
type Event struct {
	ID         uuid.UUID
	Type       string
	Payload    json.RawMessage
	OccurredAt time.Time
}

// Envelope is the JSON body written to JetStream.
type Envelope struct {
	ID         string          `json:"id"`
	Type       string          `json:"type"`
	OccurredAt time.Time       `json:"occurred_at"`
	Payload    json.RawMessage `json:"payload"`
}

// PublishArgs asks the worker to send one outbox row.
type PublishArgs struct {
	EventID string `json:"event_id"`
}

// Kind is the River job kind for a single outbox row.
func (PublishArgs) Kind() string { return "publish_outbox" }

// InsertOpts keeps one in-flight publish job per event id.
func (PublishArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{
		UniqueOpts: river.UniqueOpts{ByArgs: true},
	}
}

// SweepArgs asks the worker to publish every still-unpublished row.
type SweepArgs struct{}

// Kind is the River job kind for the unpublished-row sweep.
func (SweepArgs) Kind() string { return "publish_pending_outbox" }

// Store writes and reads the outbox table.
type Store struct {
	pool   *pgxpool.Pool
	client *river.Client[pgx.Tx]
}

// NewStore returns a store bound to the service pool.
func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

// SetClient attaches the River client used to enqueue publish jobs.
func (s *Store) SetClient(client *river.Client[pgx.Tx]) {
	s.client = client
}

// Append inserts event on the current transaction (or the pool) and, when a
// River client is set, enqueues the publisher in that same transaction.
func (s *Store) Append(ctx context.Context, event Event) error {
	if event.ID == uuid.Nil {
		event.ID = uuid.New()
	}
	if event.OccurredAt.IsZero() {
		event.OccurredAt = time.Now().UTC()
	}
	if event.Type == "" {
		return errors.New("outbox event type is empty")
	}
	if len(event.Payload) == 0 {
		event.Payload = json.RawMessage(`{}`)
	}

	db := postgres.DB(ctx, s.pool)
	_, err := db.Exec(ctx, `
		INSERT INTO outbox (id, event_type, payload, created_at)
		VALUES ($1, $2, $3, $4)`,
		event.ID, event.Type, event.Payload, event.OccurredAt)
	if err != nil {
		return fmt.Errorf("insert outbox %s: %w", event.ID, err)
	}

	if s.client == nil {
		return nil
	}
	tx, ok := postgres.TxFrom(ctx)
	if !ok {
		return errors.New("enqueue publish job: outbox append needs a transaction")
	}
	_, err = s.client.InsertTx(ctx, tx, PublishArgs{EventID: event.ID.String()}, nil)
	if err != nil {
		return fmt.Errorf("enqueue publish job: %w", err)
	}
	return nil
}

// DecodeEnvelope parses a JetStream payload.
func DecodeEnvelope(data []byte) (Envelope, error) {
	var env Envelope
	if err := json.Unmarshal(data, &env); err != nil {
		return Envelope{}, fmt.Errorf("decode envelope: %w", err)
	}
	if env.ID == "" || env.Type == "" {
		return Envelope{}, errors.New("decode envelope: missing id or type")
	}
	return env, nil
}

type row struct {
	id        uuid.UUID
	eventType string
	payload   json.RawMessage
	createdAt time.Time
	published *time.Time
}

func (s *Store) load(ctx context.Context, id uuid.UUID) (row, error) {
	var r row
	err := s.pool.QueryRow(ctx, `
		SELECT id, event_type, payload, created_at, published_at
		FROM outbox WHERE id = $1`, id).Scan(&r.id, &r.eventType, &r.payload, &r.createdAt, &r.published)
	if err != nil {
		return row{}, fmt.Errorf("load outbox %s: %w", id, err)
	}
	return r, nil
}

func (s *Store) unpublished(ctx context.Context) ([]uuid.UUID, error) {
	rows, err := s.pool.Query(ctx, `SELECT id FROM outbox WHERE published_at IS NULL ORDER BY created_at`)
	if err != nil {
		return nil, fmt.Errorf("list unpublished outbox: %w", err)
	}
	defer rows.Close()

	var ids []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan unpublished outbox: %w", err)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate unpublished outbox: %w", err)
	}
	return ids, nil
}

func (s *Store) markPublished(ctx context.Context, id uuid.UUID) error {
	_, err := s.pool.Exec(ctx, `UPDATE outbox SET published_at = now() WHERE id = $1 AND published_at IS NULL`, id)
	if err != nil {
		return fmt.Errorf("mark outbox %s published: %w", id, err)
	}
	return nil
}

func (s *Store) publishOne(ctx context.Context, bus *natsx.Conn, id uuid.UUID) error {
	r, err := s.load(ctx, id)
	if err != nil {
		return err
	}
	if r.published != nil {
		return nil
	}
	body, err := json.Marshal(Envelope{
		ID:         r.id.String(),
		Type:       r.eventType,
		OccurredAt: r.createdAt.UTC(),
		Payload:    r.payload,
	})
	if err != nil {
		return fmt.Errorf("encode envelope %s: %w", id, err)
	}
	if err := bus.Publish(ctx, natsx.Subject(r.eventType), body, r.id.String()); err != nil {
		return err
	}
	return s.markPublished(ctx, id)
}

// PublishWorker sends one outbox row to JetStream.
type PublishWorker struct {
	river.WorkerDefaults[PublishArgs]
	store *Store
	bus   *natsx.Conn
}

// NewPublishWorker returns a worker for PublishArgs.
func NewPublishWorker(store *Store, bus *natsx.Conn) *PublishWorker {
	return &PublishWorker{store: store, bus: bus}
}

// Work publishes the named outbox row.
func (w *PublishWorker) Work(ctx context.Context, job *river.Job[PublishArgs]) error {
	id, err := uuid.Parse(job.Args.EventID)
	if err != nil {
		return fmt.Errorf("parse outbox id: %w", err)
	}
	return w.store.publishOne(ctx, w.bus, id)
}

// SweepWorker publishes every unpublished outbox row.
type SweepWorker struct {
	river.WorkerDefaults[SweepArgs]
	store *Store
	bus   *natsx.Conn
}

// NewSweepWorker returns a worker for SweepArgs.
func NewSweepWorker(store *Store, bus *natsx.Conn) *SweepWorker {
	return &SweepWorker{store: store, bus: bus}
}

// Work publishes unpublished rows in creation order.
func (w *SweepWorker) Work(ctx context.Context, _ *river.Job[SweepArgs]) error {
	ids, err := w.store.unpublished(ctx)
	if err != nil {
		return err
	}
	for _, id := range ids {
		if err := w.store.publishOne(ctx, w.bus, id); err != nil {
			return err
		}
	}
	return nil
}
