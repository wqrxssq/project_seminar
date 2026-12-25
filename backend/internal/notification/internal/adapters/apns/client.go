// Package apns delivers iOS pushes over APNs HTTP/2. Empty credentials
// refuse the send without opening a network connection (ADR 0013).
package apns

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/wqrxssq/project_seminar/backend/internal/notification/internal/app"
)

const (
	productionHost = "https://api.push.apple.com"
	rpcTimeout     = 5 * time.Second
	tokenTTL       = 50 * time.Minute
)

// Client posts to APNs. A missing key means the adapter stays unused.
type Client struct {
	http     *http.Client
	keyID    string
	teamID   string
	bundleID string
	pem      string
	host     string

	mu       sync.Mutex
	cached   string
	cachedAt time.Time
}

// Config holds APNs credentials. Empty fields disable the network.
type Config struct {
	KeyID      string
	TeamID     string
	BundleID   string
	PrivateKey string
	Host       string
}

func New(cfg Config) *Client {
	host := cfg.Host
	if host == "" {
		host = productionHost
	}
	return &Client{
		http: &http.Client{
			Timeout: rpcTimeout,
			Transport: &http.Transport{
				TLSClientConfig:   &tls.Config{MinVersion: tls.VersionTLS12},
				ForceAttemptHTTP2: true,
			},
		},
		keyID: cfg.KeyID, teamID: cfg.TeamID, bundleID: cfg.BundleID, pem: cfg.PrivateKey, host: host,
	}
}

func (c *Client) ready() bool {
	return c.keyID != "" && c.teamID != "" && c.bundleID != "" && c.pem != ""
}

func (c *Client) Send(ctx context.Context, push app.Push) error {
	if !c.ready() {
		return errors.New("apns credentials missing")
	}
	token, err := c.bearer()
	if err != nil {
		return err
	}
	body, err := json.Marshal(map[string]any{
		"aps": map[string]any{"alert": "kvartirnik", "sound": "default"},
	})
	if err != nil {
		return fmt.Errorf("encode apns: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.host+"/3/device/"+push.Token, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("apns request: %w", err)
	}
	req.Header.Set("authorization", "bearer "+token)
	req.Header.Set("apns-topic", c.bundleID)
	req.Header.Set("apns-push-type", "alert")
	req.Header.Set("apns-collapse-id", push.CollapseID)
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("apns send: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("apns status %d", resp.StatusCode)
	}
	return nil
}

func (c *Client) bearer() (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.cached != "" && time.Since(c.cachedAt) < tokenTTL {
		return c.cached, nil
	}
	key, err := jwt.ParseECPrivateKeyFromPEM([]byte(c.pem))
	if err != nil {
		return "", fmt.Errorf("apns key: %w", err)
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodES256, jwt.MapClaims{
		"iss": c.teamID,
		"iat": time.Now().Unix(),
	})
	tok.Header["kid"] = c.keyID
	signed, err := tok.SignedString(key)
	if err != nil {
		return "", fmt.Errorf("apns jwt: %w", err)
	}
	c.cached = signed
	c.cachedAt = time.Now()
	return signed, nil
}
