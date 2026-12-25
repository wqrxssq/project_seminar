// Package pushfake records a local push without a phone or provider account.
package pushfake

import (
	"context"
	"log/slog"

	"github.com/wqrxssq/project_seminar/backend/internal/notification/internal/app"
)

var _ app.PushSender = (*Sender)(nil)

// Sender writes `dev push dispatched` without the raw token.
type Sender struct {
	logger *slog.Logger
}

func New(logger *slog.Logger) *Sender {
	return &Sender{logger: logger}
}

func (s *Sender) Send(ctx context.Context, push app.Push) error {
	s.logger.InfoContext(ctx, "dev push dispatched",
		"user_id", string(push.UserID),
		"task_id", string(push.TaskID),
		"type", string(push.Type),
		"collapse_id", push.CollapseID,
		"platform", push.Platform,
	)
	return nil
}
