// Package fcm delivers Android pushes through the Firebase Admin SDK.
// Empty credentials refuse the send without opening a network connection.
package fcm

import (
	"context"
	"errors"
	"fmt"

	firebase "firebase.google.com/go/v4"
	"firebase.google.com/go/v4/messaging"
	"google.golang.org/api/option"

	"github.com/wqrxssq/project_seminar/backend/internal/notification/internal/app"
)

// Client sends FCM HTTP v1 messages.
type Client struct {
	credentials string
	client      *messaging.Client
}

// Config holds the service-account JSON. Empty means unused.
type Config struct {
	CredentialsJSON string
}

func New(ctx context.Context, cfg Config) (*Client, error) {
	c := &Client{credentials: cfg.CredentialsJSON}
	if cfg.CredentialsJSON == "" {
		return c, nil
	}
	fb, err := firebase.NewApp(ctx, nil, option.WithAuthCredentialsJSON(option.ServiceAccount, []byte(cfg.CredentialsJSON)))
	if err != nil {
		return nil, fmt.Errorf("firebase app: %w", err)
	}
	msg, err := fb.Messaging(ctx)
	if err != nil {
		return nil, fmt.Errorf("firebase messaging: %w", err)
	}
	c.client = msg
	return c, nil
}

func (c *Client) Send(ctx context.Context, push app.Push) error {
	if c.credentials == "" || c.client == nil {
		return errors.New("fcm credentials missing")
	}
	_, err := c.client.Send(ctx, message(push))
	if err != nil {
		return fmt.Errorf("fcm send: %w", err)
	}
	return nil
}

// message builds a notification payload. FCM ignores collapse_key on
// notification messages, and more than four keys can drop other due pushes.
// Tag replaces the same tray notification on retry (ADR 0014).
func message(push app.Push) *messaging.Message {
	return &messaging.Message{
		Token: push.Token, //nolint:staticcheck // FCM registration tokens still use Message.Token; Fid is an installation id
		Android: &messaging.AndroidConfig{
			Notification: &messaging.AndroidNotification{
				Title: "kvartirnik",
				Body:  string(push.Type),
				Tag:   push.CollapseID,
			},
		},
		Notification: &messaging.Notification{Title: "kvartirnik", Body: string(push.Type)},
	}
}
