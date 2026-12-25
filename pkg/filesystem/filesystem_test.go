package filesystem

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestWriteReadDelete(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "nested", "file.txt")
	if err := Write(path, []byte("hello")); err != nil {
		t.Fatalf("write failed: %v", err)
	}
	data, err := Read(path)
	if err != nil {
		t.Fatalf("read failed: %v", err)
	}
	if string(data) != "hello" {
		t.Fatalf("unexpected content: %q", data)
	}
	if !Exists(path) {
		t.Fatal("expected file to exist")
	}
	if err := Delete(path); err != nil {
		t.Fatalf("delete failed: %v", err)
	}
	if Exists(path) {
		t.Fatal("expected file to be removed")
	}
	if err := Delete(path); err != nil {
		t.Fatalf("delete missing file should be nil: %v", err)
	}
}

func TestSanitizeFileName(t *testing.T) {
	got, err := SanitizeFileName("../../etc/passwd")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if strings.Contains(got, "..") || strings.Contains(got, "/") || strings.Contains(got, "\\") {
		t.Fatalf("unsafe filename: %q", got)
	}
	if _, err := SanitizeFileName("   "); err == nil {
		t.Fatal("expected error for blank name")
	}
}

func TestNormalizePath(t *testing.T) {
	root := t.TempDir()
	if _, err := NormalizePath(root, "media/photo.png"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := NormalizePath(root, "../../etc/passwd"); err == nil {
		t.Fatal("expected outside-root error")
	}
	if _, err := NormalizePath("", "a"); err == nil {
		t.Fatal("expected empty path error")
	}
}
