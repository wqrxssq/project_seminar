// Package riverx builds a River client on the service pgx pool.
package riverx

import (
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivertype"
	"github.com/riverqueue/rivercontrib/otelriver"

	"github.com/wqrxssq/project_seminar/backend/internal/platform/natsx"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/outbox"
)

// SweepEvery is the unpublished outbox retry interval.
const SweepEvery = 5 * time.Second

// New returns a client that can insert and, when workers is non-nil, work jobs.
func New(pool *pgxpool.Pool, workers *river.Workers, periodic []*river.PeriodicJob) (*river.Client[pgx.Tx], error) {
	cfg := &river.Config{
		Plugins: []rivertype.Plugin{
			otelriver.NewMiddleware(&otelriver.MiddlewareConfig{
				EnableTracePropagation:      true,
				EnableWorkSpanJobKindSuffix: true,
			}),
		},
		Workers:      workers,
		PeriodicJobs: periodic,
	}
	if workers != nil {
		cfg.Queues = map[string]river.QueueConfig{
			river.QueueDefault: {MaxWorkers: 4},
		}
	}
	client, err := river.NewClient(riverpgxv5.New(pool), cfg)
	if err != nil {
		return nil, fmt.Errorf("river client: %w", err)
	}
	return client, nil
}

// NewOutbox starts a client that publishes outbox rows and sweeps leftovers.
func NewOutbox(pool *pgxpool.Pool, store *outbox.Store, bus *natsx.Conn) (*river.Client[pgx.Tx], error) {
	workers := river.NewWorkers()
	river.AddWorker(workers, outbox.NewPublishWorker(store, bus))
	river.AddWorker(workers, outbox.NewSweepWorker(store, bus))
	return New(pool, workers, []*river.PeriodicJob{PeriodicSweep()})
}

// PeriodicSweep re-publishes leftover outbox rows.
func PeriodicSweep() *river.PeriodicJob {
	return river.NewPeriodicJob(
		river.PeriodicInterval(SweepEvery),
		func() (river.JobArgs, *river.InsertOpts) {
			return outbox.SweepArgs{}, nil
		},
		&river.PeriodicJobOpts{RunOnStart: true},
	)
}
