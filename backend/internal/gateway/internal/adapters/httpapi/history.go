package httpapi

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/wqrxssq/project_seminar/backend/internal/gateway/internal/adapters/historygrpc"
)

func (s *Server) ListHistory(ctx context.Context, req ListHistoryRequestObject) (ListHistoryResponseObject, error) {
	userID := UserIDFromContext(ctx)
	if userID == "" {
		return ListHistory401JSONResponse{UnauthorizedJSONResponse: unauthorized("missing or invalid access token")}, nil
	}
	rows, err := s.history.ListHistory(ctx, userID, req.ApartmentId.String())
	if errors.Is(err, historygrpc.ErrInvalidArgument) {
		return ListHistory400JSONResponse{BadRequestJSONResponse: badRequest(err.Error())}, nil
	}
	if errors.Is(err, historygrpc.ErrNotMember) {
		return ListHistory403JSONResponse{ForbiddenJSONResponse: forbidden("not_a_member", "not a member")}, nil
	}
	if errors.Is(err, historygrpc.ErrPremiumRequired) {
		return ListHistory403JSONResponse{ForbiddenJSONResponse: forbidden("premium_required", "premium required")}, nil
	}
	if err != nil {
		return nil, err
	}
	out := make([]HistoryEntry, 0, len(rows))
	for i := range rows {
		dto, convErr := toHistoryDTO(rows[i])
		if convErr != nil {
			return nil, convErr
		}
		out = append(out, dto)
	}
	return ListHistory200JSONResponse{Entries: out}, nil
}

func toHistoryDTO(row historygrpc.Entry) (HistoryEntry, error) {
	id, err := uuid.Parse(row.ID)
	if err != nil {
		return HistoryEntry{}, fmt.Errorf("history id: %w", err)
	}
	at, err := time.Parse(time.RFC3339, row.At)
	if err != nil {
		return HistoryEntry{}, fmt.Errorf("history at: %w", err)
	}
	dto := HistoryEntry{Id: id, Kind: HistoryEntryKind(row.Kind), At: at}
	if row.Text != "" {
		text := row.Text
		dto.Text = &text
	}
	return dto, nil
}
