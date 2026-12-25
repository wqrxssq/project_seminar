// Package sms delivers one-time codes. The log adapter is local-only;
// the live adapter talks to SMS.ru (ADR 0017).
package sms

import (
	"context"
	"log/slog"

	"github.com/wqrxssq/project_seminar/backend/internal/identity/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/identity/internal/domain"
)

var _ app.SMSSender = (*LogSender)(nil)

// LogSender writes the code to the process log. Production must not use it.
// This is the only place identity may emit a login code (ADR 0011).
type LogSender struct {
	logger *slog.Logger
}

func NewLogSender(logger *slog.Logger) *LogSender {
	return &LogSender{logger: logger}
}

func (s *LogSender) Send(ctx context.Context, phone domain.Phone, code string) error {
	s.logger.InfoContext(ctx, "dev sms dispatched", "phone", string(phone), "code", code)
	return nil
}
