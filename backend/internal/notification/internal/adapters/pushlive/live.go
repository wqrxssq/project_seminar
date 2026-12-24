// Package pushlive routes a stored platform to APNs or FCM.
package pushlive

import (
	"context"
	"fmt"

	"github.com/wqrxssq/project_seminar/backend/internal/notification/internal/app"
)

var _ app.PushSender = (*Sender)(nil)

// Sender picks the provider from the device platform.
type Sender struct {
	ios     app.PushSender
	android app.PushSender
}

func New(ios, android app.PushSender) *Sender {
	return &Sender{ios: ios, android: android}
}

func (s *Sender) Send(ctx context.Context, push app.Push) error {
	switch push.Platform {
	case "ios":
		return s.ios.Send(ctx, push)
	case "android":
		return s.android.Send(ctx, push)
	default:
		return fmt.Errorf("unknown push platform %q", push.Platform)
	}
}
