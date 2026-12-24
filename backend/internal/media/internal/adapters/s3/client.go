// Package s3 stores private object bytes through the AWS S3 API.
package s3

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"strconv"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/smithy-go"

	"github.com/wqrxssq/project_seminar/backend/internal/media/internal/app"
)

const presignTTL = 15 * time.Minute

var _ app.Blobs = (*Client)(nil)

// Config is the local or managed S3 endpoint media talks to.
type Config struct {
	Endpoint       string
	PublicEndpoint string
	Region         string
	Bucket         string
	AccessKey      string
	SecretKey      string
	UsePathStyle   bool
}

// Client reads and writes one private bucket.
type Client struct {
	api     *s3.Client
	presign *s3.PresignClient
	bucket  string
}

// New builds an S3 client. Presigned URLs use PublicEndpoint so a phone on
// the host can PUT without resolving the compose DNS name.
func New(ctx context.Context, cfg Config) (*Client, error) {
	awsCfg, err := config.LoadDefaultConfig(ctx,
		config.WithRegion(cfg.Region),
		config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(cfg.AccessKey, cfg.SecretKey, "")),
	)
	if err != nil {
		return nil, fmt.Errorf("s3 config: %w", err)
	}
	api := s3.NewFromConfig(awsCfg, s3Options(cfg.Endpoint, cfg.UsePathStyle))
	public := cfg.PublicEndpoint
	if public == "" {
		public = cfg.Endpoint
	}
	presignAPI := s3.NewFromConfig(awsCfg, s3Options(public, cfg.UsePathStyle))
	return &Client{api: api, presign: s3.NewPresignClient(presignAPI), bucket: cfg.Bucket}, nil
}

func s3Options(endpoint string, pathStyle bool) func(*s3.Options) {
	return func(o *s3.Options) {
		o.BaseEndpoint = aws.String(endpoint)
		o.UsePathStyle = pathStyle
		// RustFS rejects the SDK default CRC32 headers on PUT.
		o.RequestChecksumCalculation = aws.RequestChecksumCalculationWhenRequired
		o.ResponseChecksumValidation = aws.ResponseChecksumValidationWhenRequired
	}
}

// EnsureBucket creates the private bucket when it is missing. RustFS can
// answer /health before the S3 API leaves 503, so startup retries.
func (c *Client) EnsureBucket(ctx context.Context) error {
	var last error
	for range 20 {
		last = c.ensureBucketOnce(ctx)
		if last == nil {
			return nil
		}
		if !unavailable(last) {
			return last
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("ensure bucket: %w", ctx.Err())
		case <-time.After(500 * time.Millisecond):
		}
	}
	return last
}

func (c *Client) ensureBucketOnce(ctx context.Context) error {
	_, err := c.api.HeadBucket(ctx, &s3.HeadBucketInput{Bucket: aws.String(c.bucket)})
	if err == nil {
		return nil
	}
	if unavailable(err) {
		return fmt.Errorf("head bucket: %w", err)
	}
	_, err = c.api.CreateBucket(ctx, &s3.CreateBucketInput{Bucket: aws.String(c.bucket)})
	if err != nil && !alreadyOwned(err) {
		return fmt.Errorf("create bucket: %w", err)
	}
	return nil
}

func (c *Client) PresignPut(ctx context.Context, key, contentType string, size int64) (app.PresignedUpload, error) {
	req, err := c.presign.PresignPutObject(ctx, &s3.PutObjectInput{
		Bucket:        aws.String(c.bucket),
		Key:           aws.String(key),
		ContentType:   aws.String(contentType),
		ContentLength: aws.Int64(size),
	}, s3.WithPresignExpires(presignTTL))
	if err != nil {
		return app.PresignedUpload{}, fmt.Errorf("presign put: %w", err)
	}
	headers := map[string]string{
		"Content-Type":   contentType,
		"Content-Length": strconv.FormatInt(size, 10),
	}
	for name, values := range req.SignedHeader {
		if len(values) > 0 && name != "Host" {
			headers[name] = values[0]
		}
	}
	return app.PresignedUpload{
		Method:    req.Method,
		URL:       req.URL,
		Headers:   headers,
		ExpiresAt: time.Now().UTC().Add(presignTTL).Format(time.RFC3339),
	}, nil
}

func (c *Client) Put(ctx context.Context, key, contentType string, body []byte) error {
	_, err := c.api.PutObject(ctx, &s3.PutObjectInput{
		Bucket:        aws.String(c.bucket),
		Key:           aws.String(key),
		ContentType:   aws.String(contentType),
		ContentLength: aws.Int64(int64(len(body))),
		Body:          bytes.NewReader(body),
	})
	if err != nil {
		return fmt.Errorf("put object: %w", err)
	}
	return nil
}

func (c *Client) Get(ctx context.Context, key string) ([]byte, error) {
	out, err := c.api.GetObject(ctx, &s3.GetObjectInput{Bucket: aws.String(c.bucket), Key: aws.String(key)})
	if err != nil {
		if missing(err) {
			return nil, app.ErrNotFound
		}
		return nil, fmt.Errorf("get object: %w", err)
	}
	defer func() { _ = out.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(out.Body, 20<<20+1))
	if err != nil {
		return nil, fmt.Errorf("read object: %w", err)
	}
	return body, nil
}

func (c *Client) Open(ctx context.Context, key string) (io.ReadCloser, string, error) {
	out, err := c.api.GetObject(ctx, &s3.GetObjectInput{Bucket: aws.String(c.bucket), Key: aws.String(key)})
	if err != nil {
		if missing(err) {
			return nil, "", app.ErrNotFound
		}
		return nil, "", fmt.Errorf("open object: %w", err)
	}
	contentType := ""
	if out.ContentType != nil {
		contentType = *out.ContentType
	}
	return out.Body, contentType, nil
}

func missing(err error) bool {
	var apiErr smithy.APIError
	if !errors.As(err, &apiErr) {
		return false
	}
	switch apiErr.ErrorCode() {
	case "NoSuchKey", "NotFound", "NoSuchBucket":
		return true
	default:
		return false
	}
}

func alreadyOwned(err error) bool {
	var apiErr smithy.APIError
	if !errors.As(err, &apiErr) {
		return false
	}
	switch apiErr.ErrorCode() {
	case "BucketAlreadyOwnedByYou", "BucketAlreadyExists":
		return true
	default:
		return false
	}
}

func unavailable(err error) bool {
	var apiErr smithy.APIError
	if !errors.As(err, &apiErr) {
		return false
	}
	return apiErr.ErrorCode() == "ServiceUnavailable"
}
