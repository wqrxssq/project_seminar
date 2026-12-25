// Package notifyfake parses local store notifications without Apple or Google.
// Compose uses this adapter: real store accounts are not registered.
package notifyfake

import (
	"context"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/wqrxssq/project_seminar/backend/internal/billing/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/billing/internal/domain"
)

var _ app.NotificationParser = Parser{}

// Parser accepts App Store and Google Play envelopes whose inner payload is JSON.
// A matching STORE_NOTIFY_SECRET is required so a public POST cannot grant Premium.
type Parser struct {
	secret string
}

func New(secret string) Parser { return Parser{secret: secret} }

func (p Parser) Parse(_ context.Context, store domain.Store, payload []byte, auth app.NotifyAuth) (domain.Notification, error) {
	if p.secret == "" || subtle.ConstantTimeCompare([]byte(auth.Secret), []byte(p.secret)) != 1 {
		return domain.Notification{}, domain.ErrNotifyUnauthorized
	}
	switch store {
	case domain.StoreAppStore:
		return parseApple(payload)
	case domain.StoreGooglePlay:
		return parseGoogle(payload)
	default:
		return domain.Notification{}, fmt.Errorf("%w: %q", domain.ErrInvalidStore, store)
	}
}

type appleBody struct {
	SignedPayload string `json:"signedPayload"`
}

type appleNote struct {
	NotificationUUID string `json:"notificationUUID"`
	NotificationType string `json:"notificationType"`
	Receipt          string `json:"receipt"`
	Data             struct {
		OriginalTransactionID string `json:"originalTransactionId"`
		Receipt               string `json:"receipt"`
	} `json:"data"`
}

func parseApple(payload []byte) (domain.Notification, error) {
	var body appleBody
	if err := json.Unmarshal(payload, &body); err != nil || body.SignedPayload == "" {
		return domain.Notification{}, domain.ErrInvalidNotification
	}
	raw := []byte(body.SignedPayload)
	if !json.Valid(raw) {
		decoded, err := base64.StdEncoding.DecodeString(body.SignedPayload)
		if err != nil {
			decoded, err = base64.RawURLEncoding.DecodeString(body.SignedPayload)
		}
		if err != nil {
			return domain.Notification{}, domain.ErrInvalidNotification
		}
		raw = decoded
	}
	var note appleNote
	if err := json.Unmarshal(raw, &note); err != nil {
		return domain.Notification{}, domain.ErrInvalidNotification
	}
	receipt := note.Receipt
	if receipt == "" {
		receipt = note.Data.Receipt
	}
	if receipt == "" {
		receipt = note.Data.OriginalTransactionID
	}
	action, err := appleAction(note.NotificationType)
	if err != nil {
		return domain.Notification{}, err
	}
	if note.NotificationUUID == "" {
		return domain.Notification{}, domain.ErrInvalidNotification
	}
	return domain.Notification{ID: note.NotificationUUID, Receipt: receipt, Action: action}, nil
}

func appleAction(kind string) (domain.NotifyAction, error) {
	switch kind {
	case "SUBSCRIBED", "DID_RENEW", "DID_RECOVER":
		return domain.NotifyRenew, nil
	case "EXPIRED", "GRACE_PERIOD_EXPIRED", "REFUND", "REVOKE":
		return domain.NotifyRevoke, nil
	case "DID_CHANGE_RENEWAL_STATUS", "DID_FAIL_TO_RENEW", "TEST":
		return domain.NotifyIgnore, nil
	default:
		if kind == "" {
			return "", domain.ErrInvalidNotification
		}
		return domain.NotifyIgnore, nil
	}
}

type googlePush struct {
	Message struct {
		Data      string `json:"data"`
		MessageID string `json:"messageId"`
	} `json:"message"`
}

type googleNote struct {
	SubscriptionNotification *struct {
		NotificationType int    `json:"notificationType"`
		PurchaseToken    string `json:"purchaseToken"`
	} `json:"subscriptionNotification"`
	VoidedPurchaseNotification *struct {
		PurchaseToken string `json:"purchaseToken"`
	} `json:"voidedPurchaseNotification"`
	TestNotification *struct {
		Version string `json:"version"`
	} `json:"testNotification"`
}

func parseGoogle(payload []byte) (domain.Notification, error) {
	var push googlePush
	if err := json.Unmarshal(payload, &push); err != nil || push.Message.Data == "" || push.Message.MessageID == "" {
		return domain.Notification{}, domain.ErrInvalidNotification
	}
	raw, err := base64.StdEncoding.DecodeString(push.Message.Data)
	if err != nil {
		raw, err = base64.RawStdEncoding.DecodeString(push.Message.Data)
	}
	if err != nil {
		return domain.Notification{}, domain.ErrInvalidNotification
	}
	var note googleNote
	if err := json.Unmarshal(raw, &note); err != nil {
		return domain.Notification{}, domain.ErrInvalidNotification
	}
	if note.TestNotification != nil {
		return domain.Notification{ID: push.Message.MessageID, Action: domain.NotifyIgnore}, nil
	}
	if note.VoidedPurchaseNotification != nil {
		return domain.Notification{
			ID:      push.Message.MessageID,
			Receipt: note.VoidedPurchaseNotification.PurchaseToken,
			Action:  domain.NotifyRevoke,
		}, nil
	}
	if note.SubscriptionNotification == nil {
		return domain.Notification{ID: push.Message.MessageID, Action: domain.NotifyIgnore}, nil
	}
	return domain.Notification{
		ID:      push.Message.MessageID,
		Receipt: strings.TrimSpace(note.SubscriptionNotification.PurchaseToken),
		Action:  googleAction(note.SubscriptionNotification.NotificationType),
	}, nil
}

func googleAction(kind int) domain.NotifyAction {
	switch kind {
	case 1, 2, 4, 7: // recovered, renewed, purchased, restarted
		return domain.NotifyRenew
	case 12, 13: // revoked, expired
		return domain.NotifyRevoke
	default:
		// canceled, hold, grace, paused: keep access until expiry.
		return domain.NotifyIgnore
	}
}
