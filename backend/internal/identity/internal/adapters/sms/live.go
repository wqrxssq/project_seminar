package sms

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/wqrxssq/project_seminar/backend/internal/identity/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/identity/internal/domain"
)

const (
	smsruHost   = "https://sms.ru"
	rpcTimeout  = 5 * time.Second
	maxBodySize = 1 << 20
	okCode      = 100
)

var _ app.SMSSender = (*LiveSender)(nil)

// LiveSender posts a one-time code to SMS.ru. It never logs the code or
// the destination phone (ADR 0017).
type LiveSender struct {
	http    *http.Client
	apiID   string
	from    string
	baseURL string
}

// LiveConfig holds SMS.ru credentials. Empty APIID is rejected at construction.
type LiveConfig struct {
	APIID   string
	From    string
	BaseURL string
	Timeout time.Duration
	Client  *http.Client
}

// NewLiveSender builds the production adapter. Missing APIID fails closed
// so a live process cannot fall back to the log adapter.
func NewLiveSender(cfg LiveConfig) (*LiveSender, error) {
	if strings.TrimSpace(cfg.APIID) == "" {
		return nil, errors.New("SMSRU_API_ID is required when SMS_ADAPTER=live")
	}
	base := strings.TrimRight(cfg.BaseURL, "/")
	if base == "" {
		base = smsruHost
	}
	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = rpcTimeout
	}
	client := cfg.Client
	if client == nil {
		client = &http.Client{Timeout: timeout}
	}
	return &LiveSender{http: client, apiID: cfg.APIID, from: cfg.From, baseURL: base}, nil
}

func (s *LiveSender) Send(ctx context.Context, phone domain.Phone, code string) error {
	if s.apiID == "" {
		return errors.New("sms.ru credentials missing")
	}
	to := strings.TrimPrefix(string(phone), "+")
	form := url.Values{}
	form.Set("api_id", s.apiID)
	form.Set("to", to)
	form.Set("msg", "Код входа: "+code)
	form.Set("json", "1")
	form.Set("ttl", strconv.Itoa(int(domain.SignInCodeTTL.Minutes())))
	if s.from != "" {
		form.Set("from", s.from)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.baseURL+"/sms/send", strings.NewReader(form.Encode()))
	if err != nil {
		return fmt.Errorf("sms.ru request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := s.http.Do(req)
	if err != nil {
		return fmt.Errorf("sms.ru send: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBodySize))
	if err != nil {
		return fmt.Errorf("sms.ru read: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("sms.ru http %d", resp.StatusCode)
	}

	var payload smsruResponse
	if err := json.Unmarshal(body, &payload); err != nil {
		return errors.New("sms.ru response is not json")
	}
	if payload.Status != "OK" || payload.StatusCode != okCode {
		return fmt.Errorf("sms.ru status_code %d", payload.StatusCode)
	}
	item, ok := payload.SMS[to]
	if !ok && len(payload.SMS) == 1 {
		for _, only := range payload.SMS {
			item = only
			ok = true
		}
	}
	if !ok {
		return errors.New("sms.ru response missing recipient status")
	}
	if item.Status != "OK" || item.StatusCode != okCode {
		return fmt.Errorf("sms.ru recipient status_code %d", item.StatusCode)
	}
	return nil
}

type smsruResponse struct {
	Status     string                    `json:"status"`
	StatusCode int                       `json:"status_code"`
	SMS        map[string]smsruRecipient `json:"sms"`
}

type smsruRecipient struct {
	Status     string `json:"status"`
	StatusCode int    `json:"status_code"`
}
