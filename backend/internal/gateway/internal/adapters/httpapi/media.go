package httpapi

import (
	"bytes"
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/wqrxssq/project_seminar/backend/internal/gateway/internal/adapters/mediagrpc"
)

func (s *Server) GetObject(ctx context.Context, req GetObjectRequestObject) (GetObjectResponseObject, error) {
	userID := UserIDFromContext(ctx)
	if userID == "" {
		return GetObject401JSONResponse{UnauthorizedJSONResponse: unauthorized("missing or invalid access token")}, nil
	}
	got, err := s.media.DownloadObject(ctx, userID, req.ObjectId.String())
	if errors.Is(err, mediagrpc.ErrNotMember) {
		return GetObject403JSONResponse{ForbiddenJSONResponse: forbidden("not_a_member", "not a member")}, nil
	}
	if errors.Is(err, mediagrpc.ErrNotFound) {
		return GetObject404JSONResponse{NotFoundJSONResponse: notFound("not_found", "object not found")}, nil
	}
	if err != nil {
		return nil, err
	}
	body := bytes.NewReader(got.Body)
	switch got.ContentType {
	case "image/png":
		return GetObject200ImagepngResponse{Body: body, ContentLength: int64(len(got.Body))}, nil
	case "application/pdf":
		return GetObject200ApplicationpdfResponse{Body: body, ContentLength: int64(len(got.Body))}, nil
	default:
		return GetObject200ImagejpegResponse{Body: body, ContentLength: int64(len(got.Body))}, nil
	}
}

func (s *Server) CompleteObject(ctx context.Context, req CompleteObjectRequestObject) (CompleteObjectResponseObject, error) {
	userID := UserIDFromContext(ctx)
	if userID == "" {
		return CompleteObject401JSONResponse{UnauthorizedJSONResponse: unauthorized("missing or invalid access token")}, nil
	}
	got, err := s.media.CompleteObject(ctx, userID, req.ObjectId.String())
	if errors.Is(err, mediagrpc.ErrInvalidArgument) {
		return CompleteObject400JSONResponse{BadRequestJSONResponse: badRequest(err.Error())}, nil
	}
	if errors.Is(err, mediagrpc.ErrNotMember) {
		return CompleteObject403JSONResponse{ForbiddenJSONResponse: forbidden("not_a_member", "not a member")}, nil
	}
	if errors.Is(err, mediagrpc.ErrNotFound) {
		return CompleteObject404JSONResponse{NotFoundJSONResponse: notFound("not_found", "object not found")}, nil
	}
	if errors.Is(err, mediagrpc.ErrUnavailable) {
		return CompleteObject503JSONResponse{UnavailableJSONResponse: unavailable("media unavailable")}, nil
	}
	if err != nil {
		return nil, err
	}
	objectID, err := uuid.Parse(got.ObjectID)
	if err != nil {
		return nil, fmt.Errorf("object id: %w", err)
	}
	out := ObjectCompletion{ObjectId: objectID, Status: ObjectCompletionStatus(got.Status)}
	if got.RejectReason != "" {
		reason := got.RejectReason
		out.RejectReason = &reason
	}
	return CompleteObject200JSONResponse(out), nil
}
