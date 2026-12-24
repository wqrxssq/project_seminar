//go:build integration

package s3_test

import (
	"bytes"
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wqrxssq/project_seminar/backend/internal/media/internal/adapters/s3"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/testkit/s3test"
)

func TestPresignPutThenGet(t *testing.T) {
	t.Parallel()
	node := s3test.New(t)
	client, err := s3.New(t.Context(), s3.Config{
		Endpoint:       node.Endpoint,
		PublicEndpoint: node.Endpoint,
		Region:         "us-east-1",
		Bucket:         "media",
		AccessKey:      node.AccessKey,
		SecretKey:      node.SecretKey,
		UsePathStyle:   true,
	})
	require.NoError(t, err)
	require.NoError(t, client.EnsureBucket(t.Context()))

	upload, err := client.PresignPut(t.Context(), "objects/photo", "image/jpeg", 4)
	require.NoError(t, err)
	body := []byte{0xff, 0xd8, 0xff, 0x01}
	req, err := http.NewRequestWithContext(t.Context(), http.MethodPut, upload.URL, bytes.NewReader(body))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "image/jpeg")
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()
	require.Equal(t, http.StatusOK, resp.StatusCode)

	got, err := client.Get(t.Context(), "objects/photo")
	require.NoError(t, err)
	assert.Equal(t, body, got)

	rc, _, err := client.Open(t.Context(), "objects/photo")
	require.NoError(t, err)
	streamed, err := io.ReadAll(rc)
	require.NoError(t, err)
	require.NoError(t, rc.Close())
	assert.Equal(t, body, streamed)

	wrong, err := http.NewRequestWithContext(t.Context(), http.MethodPut, upload.URL, bytes.NewReader([]byte("%PDF-1.4 overwrite")))
	require.NoError(t, err)
	wrong.Header.Set("Content-Type", "image/jpeg")
	wrongResp, err := http.DefaultClient.Do(wrong)
	require.NoError(t, err)
	defer func() { _ = wrongResp.Body.Close() }()
	assert.NotEqual(t, http.StatusOK, wrongResp.StatusCode)

	require.NoError(t, client.Put(t.Context(), "objects/photo/committed", "image/jpeg", body))
	overwrite, err := http.NewRequestWithContext(t.Context(), http.MethodPut, upload.URL, bytes.NewReader(body))
	require.NoError(t, err)
	overwrite.Header.Set("Content-Type", "image/jpeg")
	overwriteResp, err := http.DefaultClient.Do(overwrite)
	require.NoError(t, err)
	defer func() { _ = overwriteResp.Body.Close() }()

	frozen, err := client.Get(t.Context(), "objects/photo/committed")
	require.NoError(t, err)
	assert.Equal(t, body, frozen)
}
