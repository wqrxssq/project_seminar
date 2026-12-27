package httpapi

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/wqrxssq/project_seminar/backend/internal/gateway/internal/adapters/documentsgrpc"
)

func (s *Server) ListDocuments(ctx context.Context, req ListDocumentsRequestObject) (ListDocumentsResponseObject, error) {
	userID := UserIDFromContext(ctx)
	if userID == "" {
		return ListDocuments401JSONResponse{UnauthorizedJSONResponse: unauthorized("missing or invalid access token")}, nil
	}
	rows, err := s.documents.ListDocuments(ctx, userID, req.ApartmentId.String())
	if errors.Is(err, documentsgrpc.ErrInvalidArgument) {
		return ListDocuments400JSONResponse{BadRequestJSONResponse: badRequest(err.Error())}, nil
	}
	if errors.Is(err, documentsgrpc.ErrNotMember) {
		return ListDocuments403JSONResponse{ForbiddenJSONResponse: forbidden("not_a_member", "not a member")}, nil
	}
	if err != nil {
		return nil, err
	}
	out := make([]Document, 0, len(rows))
	for i := range rows {
		dto, convErr := toDocumentDTO(rows[i])
		if convErr != nil {
			return nil, convErr
		}
		out = append(out, dto)
	}
	return ListDocuments200JSONResponse{Documents: out}, nil
}

func (s *Server) CreateDocument(ctx context.Context, req CreateDocumentRequestObject) (CreateDocumentResponseObject, error) {
	userID := UserIDFromContext(ctx)
	if userID == "" {
		return CreateDocument401JSONResponse{UnauthorizedJSONResponse: unauthorized("missing or invalid access token")}, nil
	}
	if req.Body == nil {
		return CreateDocument400JSONResponse{BadRequestJSONResponse: badRequest("missing body")}, nil
	}
	visibility := ""
	if req.Body.Visibility != nil {
		visibility = string(*req.Body.Visibility)
	}
	expiresOn := ""
	if req.Body.ExpiresOn != nil {
		expiresOn = req.Body.ExpiresOn.Format("2006-01-02")
	}
	got, err := s.documents.CreateDocument(
		ctx, userID, req.ApartmentId.String(), req.Body.Title, string(req.Body.Type), visibility, expiresOn,
		string(req.Body.File.ContentType), int64(req.Body.File.ByteSize),
	)
	if errors.Is(err, documentsgrpc.ErrInvalidArgument) {
		return CreateDocument400JSONResponse{BadRequestJSONResponse: badRequest(err.Error())}, nil
	}
	if errors.Is(err, documentsgrpc.ErrNotMember) {
		return CreateDocument403JSONResponse{ForbiddenJSONResponse: forbidden("not_a_member", "not a member")}, nil
	}
	if errors.Is(err, documentsgrpc.ErrUnavailable) {
		return CreateDocument503JSONResponse{UnavailableJSONResponse: unavailable("media unavailable")}, nil
	}
	if err != nil {
		return nil, err
	}
	doc, err := toDocumentDTO(got.Document)
	if err != nil {
		return nil, err
	}
	out := DocumentWriteResult{Document: doc}
	if got.Upload != nil {
		upload, convErr := toDocumentUploadDTO(*got.Upload)
		if convErr != nil {
			return nil, convErr
		}
		out.Upload = &upload
	}
	return CreateDocument201JSONResponse(out), nil
}

func (s *Server) DeleteDocument(ctx context.Context, req DeleteDocumentRequestObject) (DeleteDocumentResponseObject, error) {
	userID := UserIDFromContext(ctx)
	if userID == "" {
		return DeleteDocument401JSONResponse{UnauthorizedJSONResponse: unauthorized("missing or invalid access token")}, nil
	}
	err := s.documents.DeleteDocument(ctx, userID, req.ApartmentId.String(), req.DocumentId.String())
	if errors.Is(err, documentsgrpc.ErrInvalidArgument) {
		return DeleteDocument400JSONResponse{BadRequestJSONResponse: badRequest(err.Error())}, nil
	}
	if errors.Is(err, documentsgrpc.ErrNotMember) {
		return DeleteDocument403JSONResponse{ForbiddenJSONResponse: forbidden("not_a_member", "not a member")}, nil
	}
	if errors.Is(err, documentsgrpc.ErrCannotDelete) {
		return DeleteDocument403JSONResponse{ForbiddenJSONResponse: forbidden("cannot_delete", "cannot delete document")}, nil
	}
	if errors.Is(err, documentsgrpc.ErrNotFound) {
		return DeleteDocument404JSONResponse{NotFoundJSONResponse: notFound("not_found", "document not found")}, nil
	}
	if err != nil {
		return nil, err
	}
	return DeleteDocument204Response{}, nil
}

func toDocumentDTO(row documentsgrpc.Document) (Document, error) {
	id, err := uuid.Parse(row.ID)
	if err != nil {
		return Document{}, fmt.Errorf("document id: %w", err)
	}
	objectID, err := uuid.Parse(row.ObjectID)
	if err != nil {
		return Document{}, fmt.Errorf("document object id: %w", err)
	}
	dto := Document{
		Id: id, ObjectId: objectID, Title: row.Title, Type: DocumentType(row.Type), Visibility: DocumentVisibility(row.Visibility),
	}
	if row.ExpiresOn != "" {
		expires, parseErr := time.Parse("2006-01-02", row.ExpiresOn)
		if parseErr != nil {
			return Document{}, fmt.Errorf("document expires_on: %w", parseErr)
		}
		dto.ExpiresOn = &openapi_types.Date{Time: expires}
	}
	if row.Status != "" {
		status := DocumentStatus(row.Status)
		dto.Status = &status
	}
	return dto, nil
}

func toDocumentUploadDTO(row documentsgrpc.PresignedUpload) (PresignedUpload, error) {
	dto := PresignedUpload{Method: PresignedUploadMethod(row.Method), Url: row.URL}
	if len(row.Headers) > 0 {
		headers := row.Headers
		dto.Headers = &headers
	}
	if row.ExpiresAt != "" {
		expires, err := time.Parse(time.RFC3339, row.ExpiresAt)
		if err != nil {
			return PresignedUpload{}, fmt.Errorf("upload expiry: %w", err)
		}
		dto.ExpiresAt = &expires
	}
	return dto, nil
}
