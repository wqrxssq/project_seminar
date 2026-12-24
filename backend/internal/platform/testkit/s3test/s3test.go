// Package s3test starts a throwaway RustFS node. Only integration tests import it.
package s3test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

// Image matches docker-compose.yml so tests see the same S3 stand-in.
const Image = "rustfs/rustfs:1.0.7"

const (
	// AccessKey is the draft RustFS root key used by compose.
	AccessKey = "kvartirnik"
	// SecretKey is the draft RustFS root secret used by compose.
	SecretKey = "kvartirnik-draft" //nolint:gosec // draft compose secret, not a production credential
)

// Node is a running RustFS API.
type Node struct {
	Endpoint  string
	AccessKey string
	SecretKey string
}

// New starts RustFS and returns the host endpoint. The container is removed
// when the test ends.
func New(t *testing.T) Node {
	t.Helper()
	ctx := t.Context()
	ctr, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		Started: true,
		ContainerRequest: testcontainers.ContainerRequest{ //nolint:modernize // GenericContainerRequest is not an embedded field
			Image:        Image,
			ExposedPorts: []string{"9000/tcp"},
			Cmd:          []string{"/data"},
			Env: map[string]string{
				"RUSTFS_ACCESS_KEY":      AccessKey,
				"RUSTFS_SECRET_KEY":      SecretKey,
				"RUSTFS_ADDRESS":         ":9000",
				"RUSTFS_CONSOLE_ADDRESS": ":9001",
			},
			WaitingFor: wait.ForHTTP("/health/ready").WithPort("9000/tcp"),
		},
	})
	testcontainers.CleanupContainer(t, ctr)
	require.NoError(t, err)

	host, err := ctr.Host(ctx)
	require.NoError(t, err)
	port, err := ctr.MappedPort(ctx, "9000/tcp")
	require.NoError(t, err)
	return Node{
		Endpoint:  fmt.Sprintf("http://%s:%s", host, port.Port()),
		AccessKey: AccessKey,
		SecretKey: SecretKey,
	}
}
