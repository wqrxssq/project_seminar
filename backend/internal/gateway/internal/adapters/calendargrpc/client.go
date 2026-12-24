// Package calendargrpc calls calendar.v1.CalendarService.
package calendargrpc

import (
	"context"
	"errors"
	"fmt"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	calendarv1 "github.com/wqrxssq/project_seminar/backend/internal/gen/calendar/v1"
)

const rpcTimeout = 2 * time.Second

var (
	// ErrNotMember is returned when the caller has no role in the apartment.
	ErrNotMember = errors.New("not a member")
	// ErrApartmentNotFound is returned when the apartment id is unknown.
	ErrApartmentNotFound = errors.New("apartment not found")
	// ErrInvalidArgument is a rejected id, month, title, due date, or task kind.
	ErrInvalidArgument = errors.New("invalid argument")
	// ErrTaskClosed is returned when completion is asked of a closed task.
	ErrTaskClosed = errors.New("task closed")
)

// Task is one calendar item as returned by calendar.
type Task struct {
	ID      string
	Kind    string
	Status  string
	Month   string
	DueOn   string
	MeterID string
	Title   string
}

// Client is a CalendarService client with a per-RPC deadline.
type Client struct {
	api calendarv1.CalendarServiceClient
}

func New(conn *grpc.ClientConn) *Client {
	return &Client{api: calendarv1.NewCalendarServiceClient(conn)}
}

func (c *Client) ListTasks(ctx context.Context, userID, apartmentID, month string) ([]Task, error) {
	ctx, cancel := context.WithTimeout(ctx, rpcTimeout)
	defer cancel()
	resp, err := c.api.ListTasks(ctx, &calendarv1.ListTasksRequest{
		UserId: userID, ApartmentId: apartmentID, Month: month,
	})
	if err != nil {
		return nil, mapErr(err)
	}
	out := make([]Task, 0, len(resp.GetTasks()))
	for _, row := range resp.GetTasks() {
		out = append(out, taskFrom(row))
	}
	return out, nil
}

func (c *Client) CreateMaintenanceTask(ctx context.Context, userID, apartmentID, title, dueOn string) (Task, error) {
	ctx, cancel := context.WithTimeout(ctx, rpcTimeout)
	defer cancel()
	resp, err := c.api.CreateMaintenanceTask(ctx, &calendarv1.CreateMaintenanceTaskRequest{
		UserId: userID, ApartmentId: apartmentID, Title: title, DueOn: dueOn,
	})
	if err != nil {
		return Task{}, mapErr(err)
	}
	return taskFrom(resp.GetTask()), nil
}

func (c *Client) CompleteMaintenanceTask(ctx context.Context, userID, apartmentID, taskID string) (Task, error) {
	ctx, cancel := context.WithTimeout(ctx, rpcTimeout)
	defer cancel()
	resp, err := c.api.CompleteMaintenanceTask(ctx, &calendarv1.CompleteMaintenanceTaskRequest{
		UserId: userID, ApartmentId: apartmentID, TaskId: taskID,
	})
	if err != nil {
		return Task{}, mapErr(err)
	}
	return taskFrom(resp.GetTask()), nil
}

func taskFrom(row *calendarv1.Task) Task {
	if row == nil {
		return Task{}
	}
	return Task{
		ID: row.GetId(), Kind: row.GetKind(), Status: row.GetStatus(),
		Month: row.GetMonth(), DueOn: row.GetDueOn(), MeterID: row.GetMeterId(), Title: row.GetTitle(),
	}
}

func mapErr(err error) error {
	if err == nil {
		return nil
	}
	st, ok := status.FromError(err)
	if !ok {
		return fmt.Errorf("calendar rpc: %w", err)
	}
	switch st.Code() {
	case codes.InvalidArgument:
		return fmt.Errorf("%w: %s", ErrInvalidArgument, st.Message())
	case codes.PermissionDenied:
		return ErrNotMember
	case codes.NotFound:
		return ErrApartmentNotFound
	case codes.FailedPrecondition:
		return ErrTaskClosed
	case codes.DeadlineExceeded:
		return fmt.Errorf("calendar rpc: %w", context.DeadlineExceeded)
	case codes.Canceled:
		return fmt.Errorf("calendar rpc: %w", context.Canceled)
	default:
		return fmt.Errorf("calendar rpc: %w", err)
	}
}
