// Package billinggrpc calls billing.v1.BillingService.
package billinggrpc

import (
	"context"
	"errors"
	"fmt"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	billingv1 "github.com/wqrxssq/project_seminar/backend/internal/gen/billing/v1"
)

const rpcTimeout = 2 * time.Second

var (
	// ErrInvalidArgument is a rejected user, store, or receipt.
	ErrInvalidArgument = errors.New("invalid argument")
	// ErrTenantCannotPurchase is NFR-8: a tenant pays only without a landlord.
	ErrTenantCannotPurchase = errors.New("tenant cannot purchase")
	// ErrReceiptUsed is a reused unique store receipt.
	ErrReceiptUsed = errors.New("receipt already used")
	// ErrStoreUnavailable is a store adapter that cannot verify the receipt.
	ErrStoreUnavailable = errors.New("store unavailable")
	// ErrNotifyUnauthorized is a store notification that failed authentication.
	ErrNotifyUnauthorized = errors.New("store notification unauthorized")
)

// Entitlement is the caller's plan as returned by billing.
type Entitlement struct {
	Plan            string
	ApartmentLimit  int
	MonthlyPriceRUB int
	ExpiresAt       string
}

// Client is a BillingService client with a per-RPC deadline.
type Client struct {
	api billingv1.BillingServiceClient
}

func New(conn *grpc.ClientConn) *Client {
	return &Client{api: billingv1.NewBillingServiceClient(conn)}
}

func (c *Client) GetEntitlement(ctx context.Context, userID string) (Entitlement, error) {
	ctx, cancel := context.WithTimeout(ctx, rpcTimeout)
	defer cancel()
	resp, err := c.api.GetEntitlement(ctx, &billingv1.GetEntitlementRequest{UserId: userID})
	if err != nil {
		return Entitlement{}, mapErr(err)
	}
	return fromProto(resp.GetEntitlement()), nil
}

func (c *Client) SubmitPurchase(ctx context.Context, userID, store, receipt string) (Entitlement, error) {
	ctx, cancel := context.WithTimeout(ctx, rpcTimeout)
	defer cancel()
	resp, err := c.api.SubmitPurchase(ctx, &billingv1.SubmitPurchaseRequest{
		UserId:  userID,
		Store:   store,
		Receipt: receipt,
	})
	if err != nil {
		return Entitlement{}, mapErr(err)
	}
	return fromProto(resp.GetEntitlement()), nil
}

func (c *Client) ApplyStoreNotification(ctx context.Context, store string, payload []byte, secret, authorization string) error {
	ctx, cancel := context.WithTimeout(ctx, rpcTimeout)
	defer cancel()
	_, err := c.api.ApplyStoreNotification(ctx, &billingv1.ApplyStoreNotificationRequest{
		Store:         store,
		Payload:       payload,
		NotifySecret:  secret,
		Authorization: authorization,
	})
	return mapErr(err)
}

func fromProto(ent *billingv1.Entitlement) Entitlement {
	if ent == nil {
		return Entitlement{}
	}
	return Entitlement{
		Plan:            ent.GetPlan(),
		ApartmentLimit:  int(ent.GetApartmentLimit()),
		MonthlyPriceRUB: int(ent.GetMonthlyPriceRub()),
		ExpiresAt:       ent.GetExpiresAt(),
	}
}

func mapErr(err error) error {
	if err == nil {
		return nil
	}
	st, ok := status.FromError(err)
	if !ok {
		return fmt.Errorf("billing rpc: %w", err)
	}
	switch st.Code() {
	case codes.InvalidArgument:
		return ErrInvalidArgument
	case codes.PermissionDenied:
		return ErrTenantCannotPurchase
	case codes.AlreadyExists:
		return ErrReceiptUsed
	case codes.Unauthenticated:
		return ErrNotifyUnauthorized
	case codes.Unavailable:
		return ErrStoreUnavailable
	case codes.DeadlineExceeded:
		return fmt.Errorf("billing rpc: %w", context.DeadlineExceeded)
	case codes.Canceled:
		return fmt.Errorf("billing rpc: %w", context.Canceled)
	default:
		return fmt.Errorf("billing rpc: %w", err)
	}
}
