package filesystem

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

var ErrEmptyPath = errors.New("path is empty")
var ErrOutsideRoot = errors.New("path escapes root directory")
var ErrEmptyFileName = errors.New("file name is empty")

func EnsureDir(dir string) error {
	if strings.TrimSpace(dir) == "" {
		return ErrEmptyPath
	}
	return os.MkdirAll(dir, 0o755)
}

func Write(path string, data []byte) error {
	if strings.TrimSpace(path) == "" {
		return ErrEmptyPath
	}
	if err := EnsureDir(filepath.Dir(path)); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

func Read(path string) ([]byte, error) {
	if strings.TrimSpace(path) == "" {
		return nil, ErrEmptyPath
	}
	return os.ReadFile(path)
}

func Delete(path string) error {
	if strings.TrimSpace(path) == "" {
		return ErrEmptyPath
	}
	err := os.Remove(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

func Exists(path string) bool {
	if strings.TrimSpace(path) == "" {
		return false
	}
	_, err := os.Stat(path)
	return err == nil
}

func SanitizeFileName(name string) (string, error) {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return "", ErrEmptyFileName
	}
	trimmed = filepath.Base(trimmed)
	trimmed = strings.NewReplacer("\\", "_", "/", "_", "..", "_").Replace(trimmed)
	trimmed = strings.Trim(trimmed, ". ")
	if trimmed == "" {
		return "", ErrEmptyFileName
	}
	cleaned := strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z':
			return r
		case r >= 'A' && r <= 'Z':
			return r
		case r >= '0' && r <= '9':
			return r
		case r == '.' || r == '-' || r == '_':
			return r
		default:
			return '_'
		}
	}, trimmed)
	if cleaned == "" {
		return "", ErrEmptyFileName
	}
	return cleaned, nil
}

func NormalizePath(root, path string) (string, error) {
	if strings.TrimSpace(root) == "" || strings.TrimSpace(path) == "" {
		return "", ErrEmptyPath
	}
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	candidate := filepath.Clean(filepath.Join(absRoot, filepath.FromSlash(strings.TrimPrefix(path, "/"))))
	rel, err := filepath.Rel(absRoot, candidate)
	if err != nil {
		return "", err
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", ErrOutsideRoot
	}
	return candidate, nil
}
