package storage

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type LocalConfig struct {
	Root    string
	Timeout time.Duration
}

type Local struct {
	root      *os.Root
	timeout   time.Duration
	closeOnce sync.Once
	closeErr  error
}

var (
	_ Provider  = (*Local)(nil)
	_ io.Closer = (*Local)(nil)
)

func NewLocal(cfg LocalConfig) (*Local, error) {
	if strings.TrimSpace(cfg.Root) == "" {
		return nil, fmt.Errorf("%w: root is required", ErrInvalidConfig)
	}

	timeout, err := resolveTimeout(cfg.Timeout)
	if err != nil {
		return nil, err
	}

	rootPath, err := filepath.Abs(cfg.Root)
	if err != nil {
		return nil, fmt.Errorf("storage: resolve local root: %w", err)
	}

	if err := os.MkdirAll(rootPath, 0o750); err != nil {
		return nil, fmt.Errorf("storage: create local root: %w", err)
	}

	root, err := os.OpenRoot(rootPath)
	if err != nil {
		return nil, fmt.Errorf("storage: open local root: %w", err)
	}

	return &Local{
		root:    root,
		timeout: timeout,
	}, nil
}

func (l *Local) Put(ctx context.Context, p string, body io.Reader) error {
	p, err := normalizePath(p)
	if err != nil {
		return err
	}

	if body == nil {
		return fmt.Errorf("storage: put %q: %w", p, ErrInvalidBody)
	}

	opCtx, cancel := withTimeout(ctx, l.timeout)
	defer cancel()

	if err := opCtx.Err(); err != nil {
		return fmt.Errorf("storage: put %q: %w", p, err)
	}

	dir := path.Dir(p)
	if dir != "." {
		if err := l.root.MkdirAll(filepath.FromSlash(dir), 0o750); err != nil {
			return fmt.Errorf("storage: put %q: create directory: %w", p, err)
		}
	}

	tmpFile, tmpRelativePath, err := l.openTemp(dir)
	if err != nil {
		return fmt.Errorf("storage: put %q: create temp file: %w", p, err)
	}

	fsTempPath := filepath.FromSlash(tmpRelativePath)

	stored := false
	defer func() {
		if !stored {
			_ = tmpFile.Close()
			_ = l.root.Remove(fsTempPath)
		}
	}()

	if err := copyWithContext(opCtx, tmpFile, body); err != nil {
		return fmt.Errorf("storage: put %q: %w", p, err)
	}

	if err := tmpFile.Sync(); err != nil {
		return fmt.Errorf("storage: put %q: sync temp file: %w", p, err)
	}

	if err := tmpFile.Close(); err != nil {
		return fmt.Errorf("storage: put %q: close temp file: %w", p, err)
	}

	if err := l.root.Rename(fsTempPath, filepath.FromSlash(p)); err != nil {
		return fmt.Errorf("storage: put %q: rename temp file: %w", p, err)
	}

	stored = true
	return nil
}

func (l *Local) Get(ctx context.Context, p string) (io.ReadCloser, error) {
	p, err := normalizePath(p)
	if err != nil {
		return nil, err
	}

	opCtx, cancel := withTimeout(ctx, l.timeout)
	if err := opCtx.Err(); err != nil {
		cancel()
		return nil, fmt.Errorf("storage: get %q: %w", p, err)
	}

	file, err := l.root.Open(filepath.FromSlash(p))
	if err != nil {
		cancel()
		if errors.Is(err, fs.ErrNotExist) {
			return nil, fmt.Errorf("%w: path %q: %w", ErrNotFound, p, err)
		}
		return nil, fmt.Errorf("storage: get %q: %w", p, err)
	}

	info, err := file.Stat()
	if err != nil {
		_ = file.Close()
		cancel()
		return nil, fmt.Errorf("storage: get %q: stat: %w", p, err)
	}

	if info.IsDir() {
		_ = file.Close()
		cancel()
		return nil, fmt.Errorf("%w: path %q", ErrNotFound, p)
	}

	return &contextReadCloser{
		reader: file,
		ctx:    opCtx,
		cancel: cancel,
	}, nil
}

func (l *Local) Delete(ctx context.Context, p string) error {
	p, err := normalizePath(p)
	if err != nil {
		return err
	}

	opCtx, cancel := withTimeout(ctx, l.timeout)
	defer cancel()

	if err := opCtx.Err(); err != nil {
		return fmt.Errorf("storage: delete %q: %w", p, err)
	}

	fsPath := filepath.FromSlash(p)

	info, err := l.root.Stat(fsPath)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		return fmt.Errorf("storage: delete %q: stat: %w", p, err)
	}

	if info.IsDir() {
		return nil
	}

	if err := l.root.Remove(fsPath); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("storage: delete %q: %w", p, err)
	}

	return nil
}

func (l *Local) Close() error {
	l.closeOnce.Do(func() {
		l.closeErr = l.root.Close()
	})
	return l.closeErr
}

func (l *Local) openTemp(dir string) (*os.File, string, error) {
	const attempts = 5

	for range attempts {
		token, err := randomToken()
		if err != nil {
			return nil, "", err
		}

		name := ".tmp-" + token
		relativePath := name
		if dir != "." {
			relativePath = path.Join(dir, name)
		}

		file, err := l.root.OpenFile(
			filepath.FromSlash(relativePath),
			os.O_WRONLY|os.O_CREATE|os.O_EXCL,
			0o640,
		)
		if err == nil {
			return file, relativePath, nil
		}
		if !errors.Is(err, fs.ErrExist) {
			return nil, "", err
		}
	}

	return nil, "", errors.New("could not allocate a unique temporary file")
}

func randomToken() (string, error) {
	var buf [8]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return "", err
	}

	return hex.EncodeToString(buf[:]), nil
}

func copyWithContext(ctx context.Context, dst io.Writer, src io.Reader) error {
	buf := make([]byte, 32*1024)

	for {
		if err := ctx.Err(); err != nil {
			return err
		}

		n, readErr := src.Read(buf)
		if n > 0 {
			if _, err := dst.Write(buf[:n]); err != nil {
				return err
			}
		}

		if readErr != nil {
			if errors.Is(readErr, io.EOF) {
				return nil
			}
			return readErr
		}
	}
}
