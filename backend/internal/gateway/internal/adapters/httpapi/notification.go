package httpapi

import (
	"context"
	"errors"

	"github.com/wqrxssq/project_seminar/backend/internal/gateway/internal/adapters/notificationgrpc"
)

func (s *Server) GetNotificationPreferences(ctx context.Context, _ GetNotificationPreferencesRequestObject) (GetNotificationPreferencesResponseObject, error) {
	userID := UserIDFromContext(ctx)
	if userID == "" {
		return GetNotificationPreferences401JSONResponse{UnauthorizedJSONResponse: unauthorized("missing or invalid access token")}, nil
	}
	got, err := s.notification.GetPreferences(ctx, userID)
	if err != nil {
		return nil, err
	}
	return GetNotificationPreferences200JSONResponse(toPreferencesDTO(got)), nil
}

func (s *Server) UpdateNotificationPreferences(ctx context.Context, req UpdateNotificationPreferencesRequestObject) (UpdateNotificationPreferencesResponseObject, error) {
	userID := UserIDFromContext(ctx)
	if userID == "" {
		return UpdateNotificationPreferences401JSONResponse{UnauthorizedJSONResponse: unauthorized("missing or invalid access token")}, nil
	}
	if req.Body == nil {
		return UpdateNotificationPreferences400JSONResponse{BadRequestJSONResponse: badRequest("invalid preferences")}, nil
	}
	patch := notificationgrpc.Patch{
		Readings: req.Body.Readings, Payments: req.Body.Payments,
		Maintenance: req.Body.Maintenance, DocumentDeadlines: req.Body.DocumentDeadlines,
	}
	got, err := s.notification.UpdatePreferences(ctx, userID, patch)
	if errors.Is(err, notificationgrpc.ErrInvalidArgument) {
		return UpdateNotificationPreferences400JSONResponse{BadRequestJSONResponse: badRequest("invalid preferences")}, nil
	}
	if err != nil {
		return nil, err
	}
	return UpdateNotificationPreferences200JSONResponse(toPreferencesDTO(got)), nil
}

func toPreferencesDTO(p notificationgrpc.Preferences) NotificationPreferences {
	readings, payments, maintenance, documents := p.Readings, p.Payments, p.Maintenance, p.DocumentDeadlines
	return NotificationPreferences{
		Readings: &readings, Payments: &payments, Maintenance: &maintenance, DocumentDeadlines: &documents,
	}
}
