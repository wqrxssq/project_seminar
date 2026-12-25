// Package identitygrpc calls identity.v1.IdentityService.
package identitygrpc

import (
	"context"
	"errors"
	"fmt"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	identityv1 "github.com/wqrxssq/project_seminar/backend/internal/gen/identity/v1"
)

const rpcTimeout = 2 * time.Second

// ErrInvalidArgument is a rejected phone, platform, or token shape.
var ErrInvalidArgument = errors.New("invalid argument")

// ErrUnauthenticated is a rejected code, refresh token, or session.
var ErrUnauthenticated = errors.New("unauthenticated")

// Session is the token pair returned by login and refresh.
type Session struct {
	AccessToken  string
	RefreshToken string
	ExpiresIn    int
}

// Client is an IdentityService client with a per-RPC deadline.
type Client struct {
	api identityv1.IdentityServiceClient
}

func New(conn *grpc.ClientConn) *Client {
	return &Client{api: identityv1.NewIdentityServiceClient(conn)}
}

func (c *Client) RequestSignInCode(ctx context.Context, phone string) error {
	ctx, cancel := context.WithTimeout(ctx, rpcTimeout)
	defer cancel()
	_, err := c.api.RequestSignInCode(ctx, &identityv1.RequestSignInCodeRequest{Phone: phone})
	return mapErr(err)
}

func (c *Client) CreateSession(ctx context.Context, phone, code string) (Session, error) {
	ctx, cancel := context.WithTimeout(ctx, rpcTimeout)
	defer cancel()
	resp, err := c.api.CreateSession(ctx, &identityv1.CreateSessionRequest{Phone: phone, Code: code})
	if err != nil {
		return Session{}, mapErr(err)
	}
	return Session{
		AccessToken:  resp.GetAccessToken(),
		RefreshToken: resp.GetRefreshToken(),
		ExpiresIn:    int(resp.GetExpiresIn()),
	}, nil
}

func (c *Client) RefreshSession(ctx context.Context, refreshToken string) (Session, error) {
	ctx, cancel := context.WithTimeout(ctx, rpcTimeout)
	defer cancel()
	resp, err := c.api.RefreshSession(ctx, &identityv1.RefreshSessionRequest{RefreshToken: refreshToken})
	if err != nil {
		return Session{}, mapErr(err)
	}
	return Session{
		AccessToken:  resp.GetAccessToken(),
		RefreshToken: resp.GetRefreshToken(),
		ExpiresIn:    int(resp.GetExpiresIn()),
	}, nil
}

func (c *Client) RevokeSession(ctx context.Context, userID, sessionID string) error {
	ctx, cancel := context.WithTimeout(ctx, rpcTimeout)
	defer cancel()
	_, err := c.api.RevokeSession(ctx, &identityv1.RevokeSessionRequest{UserId: userID, SessionId: sessionID})
	return mapErr(err)
}

func (c *Client) PutDevice(ctx context.Context, userID, platform, pushToken, timezone string) error {
	ctx, cancel := context.WithTimeout(ctx, rpcTimeout)
	defer cancel()
	_, err := c.api.PutDevice(ctx, &identityv1.PutDeviceRequest{
		UserId:    userID,
		Platform:  platform,
		PushToken: pushToken,
		Timezone:  timezone,
	})
	return mapErr(err)
}

func mapErr(err error) error {
	if err == nil {
		return nil
	}
	switch status.Code(err) {
	case codes.InvalidArgument:
		return ErrInvalidArgument
	case codes.Unauthenticated:
		return ErrUnauthenticated
	default:
		return fmt.Errorf("identity rpc: %w", err)
	}
}
