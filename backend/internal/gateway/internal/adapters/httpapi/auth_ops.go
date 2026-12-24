package httpapi

import (
	"context"
	"errors"

	"github.com/wqrxssq/project_seminar/backend/internal/gateway/internal/adapters/identitygrpc"
)

func (s *Server) RequestSignInCode(ctx context.Context, req RequestSignInCodeRequestObject) (RequestSignInCodeResponseObject, error) {
	phone := ""
	if req.Body != nil {
		phone = req.Body.Phone
	}
	if err := s.identity.RequestSignInCode(ctx, phone); err != nil {
		if errors.Is(err, identitygrpc.ErrInvalidArgument) {
			return RequestSignInCode400JSONResponse{BadRequestJSONResponse: badRequest("invalid phone")}, nil
		}
		return nil, err
	}
	return RequestSignInCode202Response{}, nil
}

func (s *Server) CreateSession(ctx context.Context, req CreateSessionRequestObject) (CreateSessionResponseObject, error) {
	phone, code := "", ""
	if req.Body != nil {
		phone = req.Body.Phone
		code = req.Body.Code
	}
	session, err := s.identity.CreateSession(ctx, phone, code)
	if errors.Is(err, identitygrpc.ErrInvalidArgument) {
		return CreateSession400JSONResponse{BadRequestJSONResponse: badRequest("invalid phone")}, nil
	}
	if errors.Is(err, identitygrpc.ErrUnauthenticated) {
		return CreateSession401JSONResponse{UnauthorizedJSONResponse: unauthorized("invalid sign-in code")}, nil
	}
	if err != nil {
		return nil, err
	}
	return CreateSession200JSONResponse(toSessionDTO(session)), nil
}

func (s *Server) RefreshSession(ctx context.Context, req RefreshSessionRequestObject) (RefreshSessionResponseObject, error) {
	refresh := ""
	if req.Body != nil {
		refresh = req.Body.RefreshToken
	}
	session, err := s.identity.RefreshSession(ctx, refresh)
	if errors.Is(err, identitygrpc.ErrUnauthenticated) || errors.Is(err, identitygrpc.ErrInvalidArgument) {
		return RefreshSession401JSONResponse{UnauthorizedJSONResponse: unauthorized("invalid refresh token")}, nil
	}
	if err != nil {
		return nil, err
	}
	return RefreshSession200JSONResponse(toSessionDTO(session)), nil
}

func (s *Server) DeleteCurrentSession(ctx context.Context, _ DeleteCurrentSessionRequestObject) (DeleteCurrentSessionResponseObject, error) {
	userID := UserIDFromContext(ctx)
	sessionID := SessionIDFromContext(ctx)
	if userID == "" || sessionID == "" {
		return DeleteCurrentSession401JSONResponse{UnauthorizedJSONResponse: unauthorized("missing or invalid access token")}, nil
	}
	if err := s.identity.RevokeSession(ctx, userID, sessionID); err != nil {
		if errors.Is(err, identitygrpc.ErrUnauthenticated) || errors.Is(err, identitygrpc.ErrInvalidArgument) {
			return DeleteCurrentSession401JSONResponse{UnauthorizedJSONResponse: unauthorized("missing or invalid access token")}, nil
		}
		return nil, err
	}
	return DeleteCurrentSession204Response{}, nil
}

func (s *Server) PutDevice(ctx context.Context, req PutDeviceRequestObject) (PutDeviceResponseObject, error) {
	userID := UserIDFromContext(ctx)
	if userID == "" {
		return PutDevice401JSONResponse{UnauthorizedJSONResponse: unauthorized("missing or invalid access token")}, nil
	}
	platform, token, timezone := "", "", ""
	if req.Body != nil {
		platform = string(req.Body.Platform)
		token = req.Body.PushToken
		if req.Body.Timezone != nil {
			timezone = *req.Body.Timezone
		}
	}
	if err := s.identity.PutDevice(ctx, userID, platform, token, timezone); err != nil {
		if errors.Is(err, identitygrpc.ErrUnauthenticated) {
			return PutDevice401JSONResponse{UnauthorizedJSONResponse: unauthorized("missing or invalid access token")}, nil
		}
		if errors.Is(err, identitygrpc.ErrInvalidArgument) {
			return PutDevice400JSONResponse{BadRequestJSONResponse: badRequest("invalid device")}, nil
		}
		return nil, err
	}
	return PutDevice204Response{}, nil
}

func toSessionDTO(s identitygrpc.Session) Session {
	return Session{AccessToken: s.AccessToken, RefreshToken: s.RefreshToken, ExpiresIn: s.ExpiresIn}
}

func badRequest(msg string) BadRequestJSONResponse {
	var e BadRequestJSONResponse
	e.Error.Code = "bad_request"
	e.Error.Message = msg
	return e
}

func unauthorized(msg string) UnauthorizedJSONResponse {
	var e UnauthorizedJSONResponse
	e.Error.Code = "unauthorized"
	e.Error.Message = msg
	return e
}
