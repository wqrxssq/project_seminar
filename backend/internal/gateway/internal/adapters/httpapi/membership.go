package httpapi

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/google/uuid"

	"github.com/wqrxssq/project_seminar/backend/internal/gateway/internal/adapters/membershipgrpc"
)

func (s *Server) CreateInvite(ctx context.Context, req CreateInviteRequestObject) (CreateInviteResponseObject, error) {
	userID := UserIDFromContext(ctx)
	if userID == "" {
		return CreateInvite401JSONResponse{UnauthorizedJSONResponse: unauthorized("missing or invalid access token")}, nil
	}
	kind := ""
	if req.Body != nil {
		kind = string(req.Body.Kind)
	}
	got, err := s.membership.CreateInvite(ctx, req.ApartmentId.String(), userID, kind)
	if mapped, ok := inviteErrorCreate(err); ok {
		return mapped, nil
	}
	if err != nil {
		return nil, err
	}
	return CreateInvite201JSONResponse{
		Code:      got.Code,
		Kind:      InviteKind(got.Kind),
		ExpiresAt: got.ExpiresAt,
		Url:       inviteShareURL(s.inviteLinkBase, got.Code),
	}, nil
}

func (s *Server) GetInvite(ctx context.Context, req GetInviteRequestObject) (GetInviteResponseObject, error) {
	userID := UserIDFromContext(ctx)
	if userID == "" {
		return GetInvite401JSONResponse{UnauthorizedJSONResponse: unauthorized("missing or invalid access token")}, nil
	}
	got, err := s.membership.PreviewInvite(ctx, req.Code, userID)
	if errors.Is(err, membershipgrpc.ErrInviteExpired) {
		return GetInvite410JSONResponse{GoneJSONResponse: gone("invite_expired", "invite expired")}, nil
	}
	if errors.Is(err, membershipgrpc.ErrInviteNotFound) {
		return GetInvite404JSONResponse{NotFoundJSONResponse: notFound("not_found", "invite not found")}, nil
	}
	if errors.Is(err, membershipgrpc.ErrInvalidArgument) {
		return GetInvite400JSONResponse{BadRequestJSONResponse: badRequest("invalid invite")}, nil
	}
	if err != nil {
		return nil, err
	}
	apt, err := uuid.Parse(got.ApartmentID)
	if err != nil {
		return nil, fmt.Errorf("apartment id: %w", err)
	}
	return GetInvite200JSONResponse{
		ApartmentId: apt,
		Role:        InvitePreviewRole(got.Role),
		Kind:        InvitePreviewKind(got.Kind),
		ExpiresAt:   got.ExpiresAt,
	}, nil
}

func (s *Server) AcceptInvite(ctx context.Context, req AcceptInviteRequestObject) (AcceptInviteResponseObject, error) {
	userID := UserIDFromContext(ctx)
	if userID == "" {
		return AcceptInvite401JSONResponse{UnauthorizedJSONResponse: unauthorized("missing or invalid access token")}, nil
	}
	got, err := s.membership.AcceptInvite(ctx, req.Code, userID)
	if errors.Is(err, membershipgrpc.ErrInviteExpired) {
		return AcceptInvite410JSONResponse{GoneJSONResponse: gone("invite_expired", "invite expired")}, nil
	}
	if errors.Is(err, membershipgrpc.ErrInviteNotFound) {
		return AcceptInvite404JSONResponse{NotFoundJSONResponse: notFound("not_found", "invite not found")}, nil
	}
	if errors.Is(err, membershipgrpc.ErrPremiumRequired) {
		return AcceptInvite403JSONResponse{ForbiddenJSONResponse: forbidden("premium_required", "premium required")}, nil
	}
	if errors.Is(err, membershipgrpc.ErrConflict) {
		return AcceptInvite409JSONResponse{ConflictJSONResponse: conflict("already a member of the other side")}, nil
	}
	if errors.Is(err, membershipgrpc.ErrInvalidArgument) {
		return AcceptInvite400JSONResponse{BadRequestJSONResponse: badRequest("invalid invite")}, nil
	}
	if err != nil {
		return nil, err
	}
	apt, err := uuid.Parse(got.ApartmentID)
	if err != nil {
		return nil, fmt.Errorf("apartment id: %w", err)
	}
	owner := got.Owner
	return AcceptInvite200JSONResponse{
		ApartmentId: apt,
		Role:        AcceptInviteResultRole(got.Role),
		Owner:       &owner,
	}, nil
}

func (s *Server) TransferOwnership(ctx context.Context, req TransferOwnershipRequestObject) (TransferOwnershipResponseObject, error) {
	userID := UserIDFromContext(ctx)
	if userID == "" {
		return TransferOwnership401JSONResponse{UnauthorizedJSONResponse: unauthorized("missing or invalid access token")}, nil
	}
	if req.Body == nil {
		return TransferOwnership400JSONResponse{BadRequestJSONResponse: badRequest("missing user_id")}, nil
	}
	err := s.membership.TransferOwnership(ctx, req.ApartmentId.String(), userID, req.Body.UserId.String())
	if errors.Is(err, membershipgrpc.ErrNotMember) || errors.Is(err, membershipgrpc.ErrNotOwner) || errors.Is(err, membershipgrpc.ErrWrongSide) {
		return TransferOwnership403JSONResponse{ForbiddenJSONResponse: forbidden(ownerCode(err), err.Error())}, nil
	}
	if errors.Is(err, membershipgrpc.ErrConflict) {
		return TransferOwnership409JSONResponse{ConflictJSONResponse: conflict("owner transfer conflict")}, nil
	}
	if errors.Is(err, membershipgrpc.ErrInvalidArgument) {
		return TransferOwnership400JSONResponse{BadRequestJSONResponse: badRequest("invalid ownership transfer")}, nil
	}
	if err != nil {
		return nil, err
	}
	return TransferOwnership204Response{}, nil
}

func (s *Server) RemoveMember(ctx context.Context, req RemoveMemberRequestObject) (RemoveMemberResponseObject, error) {
	userID := UserIDFromContext(ctx)
	if userID == "" {
		return RemoveMember401JSONResponse{UnauthorizedJSONResponse: unauthorized("missing or invalid access token")}, nil
	}
	err := s.membership.RemoveMember(ctx, req.ApartmentId.String(), userID, req.UserId.String())
	if errors.Is(err, membershipgrpc.ErrNotMember) || errors.Is(err, membershipgrpc.ErrNotOwner) || errors.Is(err, membershipgrpc.ErrWrongSide) {
		return RemoveMember403JSONResponse{ForbiddenJSONResponse: forbidden(ownerCode(err), err.Error())}, nil
	}
	if errors.Is(err, membershipgrpc.ErrConflict) {
		return RemoveMember409JSONResponse{ConflictJSONResponse: conflict("member removal conflict")}, nil
	}
	if errors.Is(err, membershipgrpc.ErrInvalidArgument) {
		return RemoveMember400JSONResponse{BadRequestJSONResponse: badRequest("invalid member")}, nil
	}
	if err != nil {
		return nil, err
	}
	return RemoveMember204Response{}, nil
}

func (s *Server) CloseTenantSide(ctx context.Context, req CloseTenantSideRequestObject) (CloseTenantSideResponseObject, error) {
	userID := UserIDFromContext(ctx)
	if userID == "" {
		return CloseTenantSide401JSONResponse{UnauthorizedJSONResponse: unauthorized("missing or invalid access token")}, nil
	}
	err := s.membership.CloseTenantSide(ctx, req.ApartmentId.String(), userID)
	if errors.Is(err, membershipgrpc.ErrNotMember) || errors.Is(err, membershipgrpc.ErrNotOwner) || errors.Is(err, membershipgrpc.ErrWrongSide) {
		return CloseTenantSide403JSONResponse{ForbiddenJSONResponse: forbidden(ownerCode(err), err.Error())}, nil
	}
	if errors.Is(err, membershipgrpc.ErrConflict) {
		return CloseTenantSide409JSONResponse{ConflictJSONResponse: conflict("tenant side closure conflict")}, nil
	}
	if errors.Is(err, membershipgrpc.ErrInvalidArgument) {
		return CloseTenantSide400JSONResponse{BadRequestJSONResponse: badRequest("invalid tenant side closure")}, nil
	}
	if err != nil {
		return nil, err
	}
	return CloseTenantSide204Response{}, nil
}

func inviteShareURL(base, code string) string {
	if base == "" {
		base = DefaultInviteLinkBase
	}
	return strings.TrimRight(base, "/") + "/" + url.PathEscape(code)
}

func inviteErrorCreate(err error) (CreateInviteResponseObject, bool) {
	if err == nil {
		return nil, false
	}
	if errors.Is(err, membershipgrpc.ErrPremiumRequired) {
		return CreateInvite403JSONResponse{ForbiddenJSONResponse: forbidden("premium_required", "premium required")}, true
	}
	if errors.Is(err, membershipgrpc.ErrNotMember) {
		return CreateInvite403JSONResponse{ForbiddenJSONResponse: forbidden("not_a_member", "not a member")}, true
	}
	if errors.Is(err, membershipgrpc.ErrConflict) {
		return CreateInvite409JSONResponse{ConflictJSONResponse: conflict("invite conflict")}, true
	}
	if errors.Is(err, membershipgrpc.ErrInvalidArgument) {
		return CreateInvite400JSONResponse{BadRequestJSONResponse: badRequest("invalid invite")}, true
	}
	return nil, false
}

func ownerCode(err error) string {
	switch {
	case errors.Is(err, membershipgrpc.ErrNotOwner):
		return "not_owner"
	case errors.Is(err, membershipgrpc.ErrWrongSide):
		return "wrong_side"
	default:
		return "not_a_member"
	}
}

func gone(code, msg string) GoneJSONResponse {
	var e GoneJSONResponse
	e.Error.Code = code
	e.Error.Message = msg
	return e
}
