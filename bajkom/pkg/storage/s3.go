package storage

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
)

type S3Config struct {
	Bucket          string
	Region          string
	Endpoint        string
	AccessKeyID     string
	SecretAccessKey string
	SessionToken    string
	UsePathStyle    bool
	Timeout         time.Duration
}

type S3 struct {
	client  *s3.Client
	bucket  string
	timeout time.Duration
}

var _ Provider = (*S3)(nil)

func NewS3(ctx context.Context, cfg S3Config) (*S3, error) {
	bucket := strings.TrimSpace(cfg.Bucket)
	if bucket == "" {
		return nil, fmt.Errorf("%w: bucket is required", ErrInvalidConfig)
	}

	timeout, err := resolveTimeout(cfg.Timeout)
	if err != nil {
		return nil, err
	}

	if err := validateS3Credentials(cfg); err != nil {
		return nil, err
	}

	if err := validateS3Endpoint(cfg.Endpoint); err != nil {
		return nil, err
	}

	loadOptions := make([]func(*awsconfig.LoadOptions) error, 0, 2)
	if cfg.Region != "" {
		loadOptions = append(loadOptions, awsconfig.WithRegion(cfg.Region))
	}

	if cfg.AccessKeyID != "" {
		loadOptions = append(loadOptions, awsconfig.WithCredentialsProvider(
			credentials.NewStaticCredentialsProvider(
				cfg.AccessKeyID,
				cfg.SecretAccessKey,
				cfg.SessionToken,
			),
		))
	}

	awsCfg, err := awsconfig.LoadDefaultConfig(ctx, loadOptions...)
	if err != nil {
		return nil, fmt.Errorf("storage: load aws config: %w", err)
	}
	if awsCfg.Region == "" {
		return nil, fmt.Errorf("%w: region is required", ErrInvalidConfig)
	}

	client := s3.NewFromConfig(awsCfg, func(options *s3.Options) {
		if cfg.Endpoint != "" {
			options.BaseEndpoint = aws.String(cfg.Endpoint)
		}
		options.UsePathStyle = cfg.UsePathStyle
	})

	return &S3{
		client:  client,
		bucket:  bucket,
		timeout: timeout,
	}, nil
}

func (s *S3) Put(ctx context.Context, p string, body io.Reader) error {
	p, err := normalizePath(p)
	if err != nil {
		return err
	}

	if body == nil {
		return fmt.Errorf("storage: put %q: %w", p, ErrInvalidBody)
	}

	opCtx, cancel := withTimeout(ctx, s.timeout)
	defer cancel()

	if err := opCtx.Err(); err != nil {
		return fmt.Errorf("storage: put %q: %w", p, err)
	}

	_, err = s.client.PutObject(opCtx, &s3.PutObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(p),
		Body:   body,
	})
	if err != nil {
		return fmt.Errorf("storage: s3 put %q: %w", p, err)
	}

	return nil
}

func (s *S3) Get(ctx context.Context, p string) (io.ReadCloser, error) {
	p, err := normalizePath(p)
	if err != nil {
		return nil, err
	}

	opCtx, cancel := withTimeout(ctx, s.timeout)
	if err := opCtx.Err(); err != nil {
		cancel()
		return nil, fmt.Errorf("storage: get %q: %w", p, err)
	}

	output, err := s.client.GetObject(opCtx, &s3.GetObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(p),
	})
	if err != nil {
		cancel()
		if isS3NotFound(err) {
			return nil, fmt.Errorf("%w: path %q: %w", ErrNotFound, p, err)
		}
		return nil, fmt.Errorf("storage: s3 get %q: %w", p, err)
	}

	if output.Body == nil {
		cancel()
		return nil, fmt.Errorf("storage: s3 get %q: empty response body", p)
	}

	return &contextReadCloser{
		reader: output.Body,
		ctx:    opCtx,
		cancel: cancel,
	}, nil
}

func (s *S3) Delete(ctx context.Context, p string) error {
	p, err := normalizePath(p)
	if err != nil {
		return err
	}

	opCtx, cancel := withTimeout(ctx, s.timeout)
	defer cancel()

	if err := opCtx.Err(); err != nil {
		return fmt.Errorf("storage: delete %q: %w", p, err)
	}

	_, err = s.client.DeleteObject(opCtx, &s3.DeleteObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(p),
	})
	if err != nil && !isS3NotFound(err) {
		return fmt.Errorf("storage: s3 delete %q: %w", p, err)
	}

	return nil
}

type errorCoder interface {
	error
	ErrorCode() string
}

func isS3NotFound(err error) bool {
	if err == nil {
		return false
	}

	if _, ok := errors.AsType[*types.NoSuchKey](err); ok {
		return true
	}

	if coder, ok := errors.AsType[errorCoder](err); ok {
		code := coder.ErrorCode()
		return code == "NoSuchKey" || code == "NotFound"
	}

	return false
}

func validateS3Credentials(cfg S3Config) error {
	hasAccessKey := strings.TrimSpace(cfg.AccessKeyID) != ""
	hasSecretKey := strings.TrimSpace(cfg.SecretAccessKey) != ""

	if hasAccessKey != hasSecretKey {
		return fmt.Errorf("%w: access key id and secret access key must be provided together", ErrInvalidConfig)
	}

	if strings.TrimSpace(cfg.SessionToken) != "" && !hasAccessKey {
		return fmt.Errorf("%w: session token requires access key id and secret access key", ErrInvalidConfig)
	}

	return nil
}

func validateS3Endpoint(endpoint string) error {
	if endpoint == "" {
		return nil
	}

	parsed, err := url.Parse(endpoint)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return fmt.Errorf("%w: invalid s3 endpoint %q", ErrInvalidConfig, endpoint)
	}

	return nil
}
