// Package natstest starts a throwaway JetStream server. Only integration
// tests import it.
package natstest

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	tcnats "github.com/testcontainers/testcontainers-go/modules/nats"
)

// Image matches docker-compose.yml so tests see the same server version.
const Image = "nats:2.15-alpine"

// New returns a client URL for a fresh JetStream node. The container is
// removed when the test ends.
func New(t *testing.T) string {
	t.Helper()
	ctx := t.Context()

	ctr, err := tcnats.Run(ctx, Image)
	testcontainers.CleanupContainer(t, ctr)
	require.NoError(t, err)

	url, err := ctr.ConnectionString(ctx)
	require.NoError(t, err)
	return url
}
