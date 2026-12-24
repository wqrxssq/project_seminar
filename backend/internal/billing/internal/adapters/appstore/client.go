// Package appstore verifies App Store receipts through the App Store Server API.
// verifyReceipt is deprecated; production looks up Get Transaction Info.
// Local compose does not select this adapter: it needs an In-App Purchase key.
package appstore

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/wqrxssq/project_seminar/backend/internal/billing/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/billing/internal/domain"
)

const (
	productionHost = "https://api.storekit.apple.com"
	sandboxHost    = "https://api.storekit-sandbox.apple.com"
	rpcTimeout     = 5 * time.Second
)

var _ app.StoreVerifier = (*Client)(nil)

// Client calls Get Transaction Info. The receipt is the StoreKit transaction id.
type Client struct {
	http    *http.Client
	token   string
	sandbox bool
}

// Config holds App Store Server API credentials. Empty Key means the adapter
// stays unused.
type Config struct {
	BearerToken string
	Sandbox     bool
}

func New(cfg Config) *Client {
	return &Client{
		http:    &http.Client{Timeout: rpcTimeout},
		token:   cfg.BearerToken,
		sandbox: cfg.Sandbox,
	}
}

func (c *Client) Verify(ctx context.Context, _ domain.Store, receipt string) (bool, error) {
	if c.token == "" {
		return false, fmt.Errorf("%w: app store credentials missing", domain.ErrStoreUnavailable)
	}
	host := productionHost
	if c.sandbox {
		host = sandboxHost
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, host+"/inApps/v1/transactions/"+receipt, http.NoBody)
	if err != nil {
		return false, fmt.Errorf("app store request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	resp, err := c.http.Do(req)
	if err != nil {
		return false, fmt.Errorf("%w: %w", domain.ErrStoreUnavailable, err)
	}
	defer func() { _ = resp.Body.Close() }()
	switch resp.StatusCode {
	case http.StatusOK:
		return true, nil
	case http.StatusNotFound:
		return false, nil
	default:
		return false, fmt.Errorf("%w: app store status %d", domain.ErrStoreUnavailable, resp.StatusCode)
	}
}
