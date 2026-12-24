// Package paymentsgrpc calls payments.v1.PaymentsService.
package paymentsgrpc

import (
	"context"
	"errors"
	"fmt"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	paymentsv1 "github.com/wqrxssq/project_seminar/backend/internal/gen/payments/v1"
)

const rpcTimeout = 2 * time.Second

var (
	// ErrNotMember is returned when the caller has no role in the apartment.
	ErrNotMember = errors.New("not a member")
	// ErrCannotConfirm is returned when a tenant tries to close a two-sided month.
	ErrCannotConfirm = errors.New("cannot confirm")
	// ErrTwoSides is returned when submission is used while two sides exist.
	ErrTwoSides = errors.New("two sides")
	// ErrInvalidArgument is a rejected id, month, or file intent.
	ErrInvalidArgument = errors.New("invalid argument")
	// ErrUnavailable is returned when media cannot reserve a receipt.
	ErrUnavailable = errors.New("unavailable")
)

// Payment is the month marker as returned by payments.
type Payment struct {
	Month           string
	Status          string
	ReceiptObjectID string
}

// PresignedUpload is the PUT the phone sends to object storage.
type PresignedUpload struct {
	Method    string
	URL       string
	Headers   map[string]string
	ExpiresAt string
}

// WriteResult is the receipt reservation: waiting for bytes.
type WriteResult struct {
	Status string
	Upload *PresignedUpload
}

// Client is a PaymentsService client with a per-RPC deadline.
type Client struct {
	api paymentsv1.PaymentsServiceClient
}

func New(conn *grpc.ClientConn) *Client {
	return &Client{api: paymentsv1.NewPaymentsServiceClient(conn)}
}

func (c *Client) GetPayment(ctx context.Context, userID, apartmentID, month string) (Payment, error) {
	ctx, cancel := context.WithTimeout(ctx, rpcTimeout)
	defer cancel()
	resp, err := c.api.GetPayment(ctx, &paymentsv1.GetPaymentRequest{
		UserId: userID, ApartmentId: apartmentID, Month: month,
	})
	if err != nil {
		return Payment{}, mapErr(err)
	}
	return paymentFrom(resp.GetPayment()), nil
}

func (c *Client) AttachReceipt(ctx context.Context, userID, apartmentID, month, contentType string, byteSize int64) (WriteResult, error) {
	ctx, cancel := context.WithTimeout(ctx, rpcTimeout)
	defer cancel()
	resp, err := c.api.AttachReceipt(ctx, &paymentsv1.AttachReceiptRequest{
		UserId: userID, ApartmentId: apartmentID, Month: month, ContentType: contentType, ByteSize: byteSize,
	})
	if err != nil {
		return WriteResult{}, mapErr(err)
	}
	return writeFrom(resp.GetResult()), nil
}

func (c *Client) SubmitPayment(ctx context.Context, userID, apartmentID, month string) (Payment, error) {
	ctx, cancel := context.WithTimeout(ctx, rpcTimeout)
	defer cancel()
	resp, err := c.api.SubmitPayment(ctx, &paymentsv1.SubmitPaymentRequest{
		UserId: userID, ApartmentId: apartmentID, Month: month,
	})
	if err != nil {
		return Payment{}, mapErr(err)
	}
	return paymentFrom(resp.GetPayment()), nil
}

func (c *Client) ConfirmPayment(ctx context.Context, userID, apartmentID, month string) (Payment, error) {
	ctx, cancel := context.WithTimeout(ctx, rpcTimeout)
	defer cancel()
	resp, err := c.api.ConfirmPayment(ctx, &paymentsv1.ConfirmPaymentRequest{
		UserId: userID, ApartmentId: apartmentID, Month: month,
	})
	if err != nil {
		return Payment{}, mapErr(err)
	}
	return paymentFrom(resp.GetPayment()), nil
}

func paymentFrom(row *paymentsv1.Payment) Payment {
	if row == nil {
		return Payment{}
	}
	return Payment{Month: row.GetMonth(), Status: row.GetStatus(), ReceiptObjectID: row.GetReceiptObjectId()}
}

func writeFrom(row *paymentsv1.FileWriteResult) WriteResult {
	if row == nil {
		return WriteResult{}
	}
	out := WriteResult{Status: row.GetStatus()}
	if up := row.GetUpload(); up != nil {
		out.Upload = &PresignedUpload{
			Method: up.GetMethod(), URL: up.GetUrl(), Headers: up.GetHeaders(), ExpiresAt: up.GetExpiresAt(),
		}
	}
	return out
}

func mapErr(err error) error {
	if err == nil {
		return nil
	}
	st, ok := status.FromError(err)
	if !ok {
		return fmt.Errorf("payments rpc: %w", err)
	}
	switch st.Code() {
	case codes.InvalidArgument:
		return fmt.Errorf("%w: %s", ErrInvalidArgument, st.Message())
	case codes.PermissionDenied:
		if st.Message() == "cannot confirm payment" {
			return ErrCannotConfirm
		}
		return ErrNotMember
	case codes.FailedPrecondition:
		return ErrTwoSides
	case codes.Unavailable:
		return ErrUnavailable
	case codes.DeadlineExceeded:
		return fmt.Errorf("payments rpc: %w", context.DeadlineExceeded)
	case codes.Canceled:
		return fmt.Errorf("payments rpc: %w", context.Canceled)
	default:
		return fmt.Errorf("payments rpc: %w", err)
	}
}
