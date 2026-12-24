package httpapi

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/wqrxssq/project_seminar/backend/internal/gateway/internal/adapters/meteringgrpc"
)

func (s *Server) ListMeters(ctx context.Context, req ListMetersRequestObject) (ListMetersResponseObject, error) {
	userID := UserIDFromContext(ctx)
	if userID == "" {
		return ListMeters401JSONResponse{UnauthorizedJSONResponse: unauthorized("missing or invalid access token")}, nil
	}
	rows, err := s.metering.ListMeters(ctx, userID, req.ApartmentId.String())
	if errors.Is(err, meteringgrpc.ErrNotMember) {
		return ListMeters403JSONResponse{ForbiddenJSONResponse: forbidden("not_a_member", "not a member")}, nil
	}
	if err != nil {
		return nil, err
	}
	out := make([]Meter, 0, len(rows))
	for _, row := range rows {
		dto, err := toMeterDTO(row)
		if err != nil {
			return nil, err
		}
		out = append(out, dto)
	}
	return ListMeters200JSONResponse{Meters: out}, nil
}

func (s *Server) CreateMeter(ctx context.Context, req CreateMeterRequestObject) (CreateMeterResponseObject, error) {
	userID := UserIDFromContext(ctx)
	if userID == "" {
		return CreateMeter401JSONResponse{UnauthorizedJSONResponse: unauthorized("missing or invalid access token")}, nil
	}
	kind, name := "", ""
	if req.Body != nil {
		kind = string(req.Body.Kind)
		if req.Body.Name != nil {
			name = *req.Body.Name
		}
	}
	got, err := s.metering.CreateMeter(ctx, userID, req.ApartmentId.String(), kind, name)
	if errors.Is(err, meteringgrpc.ErrInvalidArgument) {
		return CreateMeter400JSONResponse{BadRequestJSONResponse: badRequest(err.Error())}, nil
	}
	if errors.Is(err, meteringgrpc.ErrNotMember) {
		return CreateMeter403JSONResponse{ForbiddenJSONResponse: forbidden("not_a_member", "not a member")}, nil
	}
	if errors.Is(err, meteringgrpc.ErrUnavailable) {
		return CreateMeter503JSONResponse{UnavailableJSONResponse: unavailable("metering unavailable")}, nil
	}
	if err != nil {
		return nil, err
	}
	dto, err := toMeterDTO(got)
	if err != nil {
		return nil, err
	}
	return CreateMeter201JSONResponse(dto), nil
}

func (s *Server) ListReadings(ctx context.Context, req ListReadingsRequestObject) (ListReadingsResponseObject, error) {
	userID := UserIDFromContext(ctx)
	if userID == "" {
		return ListReadings401JSONResponse{UnauthorizedJSONResponse: unauthorized("missing or invalid access token")}, nil
	}
	rows, err := s.metering.ListReadings(ctx, userID, req.ApartmentId.String(), req.MeterId.String())
	if errors.Is(err, meteringgrpc.ErrNotMember) {
		return ListReadings403JSONResponse{ForbiddenJSONResponse: forbidden("not_a_member", "not a member")}, nil
	}
	if errors.Is(err, meteringgrpc.ErrNotFound) {
		return ListReadings404JSONResponse{NotFoundJSONResponse: notFound("not_found", "meter not found")}, nil
	}
	if err != nil {
		return nil, err
	}
	out := make([]Reading, 0, len(rows))
	for _, row := range rows {
		dto, err := toReadingDTO(row)
		if err != nil {
			return nil, err
		}
		out = append(out, dto)
	}
	return ListReadings200JSONResponse{Readings: out}, nil
}

func (s *Server) GetReading(ctx context.Context, req GetReadingRequestObject) (GetReadingResponseObject, error) {
	userID := UserIDFromContext(ctx)
	if userID == "" {
		return GetReading401JSONResponse{UnauthorizedJSONResponse: unauthorized("missing or invalid access token")}, nil
	}
	got, err := s.metering.GetReading(ctx, userID, req.ApartmentId.String(), req.MeterId.String(), req.Month)
	if errors.Is(err, meteringgrpc.ErrNotMember) {
		return GetReading403JSONResponse{ForbiddenJSONResponse: forbidden("not_a_member", "not a member")}, nil
	}
	if errors.Is(err, meteringgrpc.ErrNotFound) {
		return GetReading404JSONResponse{NotFoundJSONResponse: notFound("not_found", "reading not found")}, nil
	}
	if errors.Is(err, meteringgrpc.ErrInvalidArgument) {
		return GetReading404JSONResponse{NotFoundJSONResponse: notFound("not_found", "reading not found")}, nil
	}
	if err != nil {
		return nil, err
	}
	dto, err := toReadingDTO(got)
	if err != nil {
		return nil, err
	}
	return GetReading200JSONResponse(dto), nil
}

func (s *Server) PutReading(ctx context.Context, req PutReadingRequestObject) (PutReadingResponseObject, error) {
	userID := UserIDFromContext(ctx)
	if userID == "" {
		return PutReading401JSONResponse{UnauthorizedJSONResponse: unauthorized("missing or invalid access token")}, nil
	}
	if req.Body == nil {
		return PutReading400JSONResponse{BadRequestJSONResponse: badRequest("missing body")}, nil
	}
	var photo *meteringgrpc.PhotoIntent
	if req.Body.Photo != nil {
		photo = &meteringgrpc.PhotoIntent{
			ContentType: string(req.Body.Photo.ContentType),
			ByteSize:    int64(req.Body.Photo.ByteSize),
		}
	}
	got, err := s.metering.PutReading(
		ctx, userID, req.ApartmentId.String(), req.MeterId.String(), req.Month,
		float64(req.Body.Value), req.Body.ReadOn.Format("2006-01-02"), photo,
	)
	if errors.Is(err, meteringgrpc.ErrInvalidArgument) {
		return PutReading400JSONResponse{BadRequestJSONResponse: badRequest(err.Error())}, nil
	}
	if errors.Is(err, meteringgrpc.ErrNotMember) {
		return PutReading403JSONResponse{ForbiddenJSONResponse: forbidden("not_a_member", "not a member")}, nil
	}
	if errors.Is(err, meteringgrpc.ErrCannotSubmit) {
		return PutReading403JSONResponse{ForbiddenJSONResponse: forbidden("cannot_submit", "cannot submit reading")}, nil
	}
	if errors.Is(err, meteringgrpc.ErrNotFound) {
		return PutReading404JSONResponse{NotFoundJSONResponse: notFound("not_found", "meter not found")}, nil
	}
	if errors.Is(err, meteringgrpc.ErrUnavailable) {
		return PutReading503JSONResponse{UnavailableJSONResponse: unavailable("media unavailable")}, nil
	}
	if err != nil {
		return nil, err
	}
	reading, err := toReadingDTO(got.Reading)
	if err != nil {
		return nil, err
	}
	out := ReadingWriteResult{Reading: reading}
	if got.Upload != nil {
		upload, err := toUploadDTO(*got.Upload)
		if err != nil {
			return nil, err
		}
		out.Upload = &upload
	}
	return PutReading200JSONResponse(out), nil
}

func toMeterDTO(row meteringgrpc.Meter) (Meter, error) {
	id, err := uuid.Parse(row.ID)
	if err != nil {
		return Meter{}, fmt.Errorf("meter id: %w", err)
	}
	dto := Meter{Id: id, Kind: MeterKind(row.Kind)}
	if row.Name != "" {
		name := row.Name
		dto.Name = &name
	}
	return dto, nil
}

func toReadingDTO(row meteringgrpc.Reading) (Reading, error) {
	meterID, err := uuid.Parse(row.MeterID)
	if err != nil {
		return Reading{}, fmt.Errorf("reading meter id: %w", err)
	}
	readOn, err := time.Parse("2006-01-02", row.ReadOn)
	if err != nil {
		return Reading{}, fmt.Errorf("reading date: %w", err)
	}
	dto := Reading{
		MeterId: meterID,
		Month:   row.Month,
		Value:   float32(row.Value),
		ReadOn:  openapi_types.Date{Time: readOn},
		Status:  ReadingStatus(row.Status),
	}
	if row.PhotoObjectID != "" {
		photoID, err := uuid.Parse(row.PhotoObjectID)
		if err != nil {
			return Reading{}, fmt.Errorf("photo object id: %w", err)
		}
		dto.PhotoObjectId = &photoID
	}
	return dto, nil
}

func toUploadDTO(row meteringgrpc.PresignedUpload) (PresignedUpload, error) {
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
