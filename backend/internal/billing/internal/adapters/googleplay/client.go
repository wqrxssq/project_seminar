// Package googleplay verifies Google Play subscriptions through
// purchases.subscriptionsv2.get. The older purchases.subscriptions resource is
// deprecated. Local compose does not select this adapter: it needs a service
// account.
package googleplay

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/wqrxssq/project_seminar/backend/internal/billing/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/billing/internal/domain"
)

const (
	apiHost    = "https://androidpublisher.googleapis.com"
	rpcTimeout = 5 * time.Second
)

var _ app.StoreVerifier = (*Client)(nil)

// Client calls subscriptionsv2.get. The receipt is the Play purchase token.
type Client struct {
	http        *http.Client
	packageName string
	token       string
}

// Config holds Play Developer API credentials. Empty token means unused.
type Config struct {
	PackageName string
	AccessToken string
}

func New(cfg Config) *Client {
	return &Client{
		http:        &http.Client{Timeout: rpcTimeout},
		packageName: cfg.PackageName,
		token:       cfg.AccessToken,
	}
}

type subscription struct {
	State string `json:"subscriptionState"`
}

func (c *Client) Verify(ctx context.Context, _ domain.Store, receipt string) (bool, error) {
	if c.token == "" || c.packageName == "" {
		return false, fmt.Errorf("%w: google play credentials missing", domain.ErrStoreUnavailable)
	}
	path := fmt.Sprintf("%s/androidpublisher/v3/applications/%s/purchases/subscriptionsv2/tokens/%s",
		apiHost, url.PathEscape(c.packageName), url.PathEscape(receipt))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, path, http.NoBody)
	if err != nil {
		return false, fmt.Errorf("google play request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	resp, err := c.http.Do(req)
	if err != nil {
		return false, fmt.Errorf("%w: %w", domain.ErrStoreUnavailable, err)
	}
	defer func() { _ = resp.Body.Close() }()
	switch resp.StatusCode {
	case http.StatusOK:
		var body subscription
		if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
			return false, fmt.Errorf("google play decode: %w", err)
		}
		return grantsAccess(body.State), nil
	case http.StatusNotFound, http.StatusGone:
		return false, nil
	default:
		return false, fmt.Errorf("%w: google play status %d", domain.ErrStoreUnavailable, resp.StatusCode)
	}
}

func grantsAccess(state string) bool {
	switch state {
	case "SUBSCRIPTION_STATE_ACTIVE", "SUBSCRIPTION_STATE_IN_GRACE_PERIOD", "SUBSCRIPTION_STATE_CANCELED":
		return true
	default:
		return false
	}
}
