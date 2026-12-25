package storage

import (
	"context"
	"errors"
	"fmt"
	"io"
	"path"
	"strings"
	"sync"
	"time"
)

const DefaultTimeout = 30 * time.Second

var (
	ErrNotFound      = errors.New("storage: not found")
	ErrInvalidPath   = errors.New("storage: invalid path")
	ErrInvalidConfig = errors.New("storage: invalid configuration")
	ErrInvalidBody   = errors.New("storage: invalid body")
)

type Provider interface {
	Put(ctx context.Context, p string, body io.Reader) error
	Get(ctx context.Context, p string) (io.ReadCloser, error)
	Delete(ctx context.Context, p string) error
}

func normalizePath(p string) (string, error) {
	if p == "" || strings.HasPrefix(p, "/") || strings.ContainsAny(p, "\\\x00") {
		return "", fmt.Errorf("%w: %q", ErrInvalidPath, p)
	}

	cleaned := path.Clean(p)
	if cleaned != p || cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, "../") {
		return "", fmt.Errorf("%w: %q", ErrInvalidPath, p)
	}

	return p, nil
}

func resolveTimeout(timeout time.Duration) (time.Duration, error) {
	if timeout < 0 {
		return 0, fmt.Errorf("%w: negative timeout %s", ErrInvalidConfig, timeout)
	}

	if timeout == 0 {
		return DefaultTimeout, nil
	}

	return timeout, nil
}

func withTimeout(ctx context.Context, timeout time.Duration) (context.Context, context.CancelFunc) {
	if timeout <= 0 {
		return ctx, func() {}
	}

	return context.WithTimeout(ctx, timeout)
}

type contextReadCloser struct {
	reader io.ReadCloser
	ctx    context.Context
	cancel context.CancelFunc
	once   sync.Once
	err    error
}

func (r *contextReadCloser) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}

	return r.reader.Read(p)
}

func (r *contextReadCloser) Close() error {
	r.once.Do(func() {
		r.err = r.reader.Close()
		r.cancel()
	})

	return r.err
}
