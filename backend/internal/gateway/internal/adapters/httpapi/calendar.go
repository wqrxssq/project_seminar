package httpapi

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/wqrxssq/project_seminar/backend/internal/gateway/internal/adapters/calendargrpc"
)

func (s *Server) ListTasks(ctx context.Context, req ListTasksRequestObject) (ListTasksResponseObject, error) {
	userID := UserIDFromContext(ctx)
	if userID == "" {
		return ListTasks401JSONResponse{UnauthorizedJSONResponse: unauthorized("missing or invalid access token")}, nil
	}
	month := ""
	if req.Params.Month != nil {
		month = *req.Params.Month
	}
	rows, err := s.calendar.ListTasks(ctx, userID, req.ApartmentId.String(), month)
	if errors.Is(err, calendargrpc.ErrInvalidArgument) {
		return ListTasks400JSONResponse{BadRequestJSONResponse: badRequest(err.Error())}, nil
	}
	if errors.Is(err, calendargrpc.ErrNotMember) {
		return ListTasks403JSONResponse{ForbiddenJSONResponse: forbidden("not_a_member", "not a member")}, nil
	}
	if errors.Is(err, calendargrpc.ErrApartmentNotFound) {
		return ListTasks404JSONResponse{NotFoundJSONResponse: notFound("not_found", "apartment not found")}, nil
	}
	if err != nil {
		return nil, err
	}
	out := make([]Task, 0, len(rows))
	for i := range rows {
		dto, convErr := toTaskDTO(rows[i])
		if convErr != nil {
			return nil, convErr
		}
		out = append(out, dto)
	}
	return ListTasks200JSONResponse{Tasks: out}, nil
}

func (s *Server) CreateMaintenanceTask(ctx context.Context, req CreateMaintenanceTaskRequestObject) (CreateMaintenanceTaskResponseObject, error) {
	userID := UserIDFromContext(ctx)
	if userID == "" {
		return CreateMaintenanceTask401JSONResponse{UnauthorizedJSONResponse: unauthorized("missing or invalid access token")}, nil
	}
	title, dueOn := "", ""
	if req.Body != nil {
		title = req.Body.Title
		dueOn = req.Body.DueOn.Format("2006-01-02")
	}
	got, err := s.calendar.CreateMaintenanceTask(ctx, userID, req.ApartmentId.String(), title, dueOn)
	if errors.Is(err, calendargrpc.ErrInvalidArgument) {
		return CreateMaintenanceTask400JSONResponse{BadRequestJSONResponse: badRequest(err.Error())}, nil
	}
	if errors.Is(err, calendargrpc.ErrNotMember) {
		return CreateMaintenanceTask403JSONResponse{ForbiddenJSONResponse: forbidden("not_a_member", "not a member")}, nil
	}
	if errors.Is(err, calendargrpc.ErrApartmentNotFound) {
		return CreateMaintenanceTask404JSONResponse{NotFoundJSONResponse: notFound("not_found", "apartment not found")}, nil
	}
	if err != nil {
		return nil, err
	}
	dto, err := toTaskDTO(got)
	if err != nil {
		return nil, err
	}
	return CreateMaintenanceTask201JSONResponse(dto), nil
}

func (s *Server) CompleteMaintenanceTask(ctx context.Context, req CompleteMaintenanceTaskRequestObject) (CompleteMaintenanceTaskResponseObject, error) {
	userID := UserIDFromContext(ctx)
	if userID == "" {
		return CompleteMaintenanceTask401JSONResponse{UnauthorizedJSONResponse: unauthorized("missing or invalid access token")}, nil
	}
	got, err := s.calendar.CompleteMaintenanceTask(ctx, userID, req.ApartmentId.String(), req.TaskId.String())
	if errors.Is(err, calendargrpc.ErrInvalidArgument) {
		return CompleteMaintenanceTask400JSONResponse{BadRequestJSONResponse: badRequest(err.Error())}, nil
	}
	if errors.Is(err, calendargrpc.ErrNotMember) {
		return CompleteMaintenanceTask403JSONResponse{ForbiddenJSONResponse: forbidden("not_a_member", "not a member")}, nil
	}
	if errors.Is(err, calendargrpc.ErrApartmentNotFound) {
		return CompleteMaintenanceTask404JSONResponse{NotFoundJSONResponse: notFound("not_found", "task not found")}, nil
	}
	if errors.Is(err, calendargrpc.ErrTaskClosed) {
		return CompleteMaintenanceTask409JSONResponse{ConflictJSONResponse: conflict("task already closed")}, nil
	}
	if err != nil {
		return nil, err
	}
	dto, err := toTaskDTO(got)
	if err != nil {
		return nil, err
	}
	return CompleteMaintenanceTask200JSONResponse(dto), nil
}

func toTaskDTO(row calendargrpc.Task) (Task, error) {
	id, err := uuid.Parse(row.ID)
	if err != nil {
		return Task{}, fmt.Errorf("task id: %w", err)
	}
	dto := Task{Id: id, Kind: TaskKind(row.Kind), Status: TaskStatus(row.Status)}
	if row.Month != "" {
		month := row.Month
		dto.Month = &month
	}
	if row.DueOn != "" {
		due, parseErr := time.Parse("2006-01-02", row.DueOn)
		if parseErr != nil {
			return Task{}, fmt.Errorf("task due_on: %w", parseErr)
		}
		dto.DueOn = &openapi_types.Date{Time: due}
	}
	if row.MeterID != "" {
		meterID, parseErr := uuid.Parse(row.MeterID)
		if parseErr != nil {
			return Task{}, fmt.Errorf("task meter id: %w", parseErr)
		}
		dto.MeterId = &meterID
	}
	if row.Title != "" {
		title := row.Title
		dto.Title = &title
	}
	return dto, nil
}
