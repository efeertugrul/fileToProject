package filesystem

import (
	"os"
	"path/filepath"
	"testing"
)

func NewTempLocalFS(t *testing.T) (*LocalFS, string) {
	t.Helper()

	root := t.TempDir()
	fs, err := NewLocalFS(root, nil)
	if err != nil {
		t.Fatalf("NewLocalFS() error = %v", err)
	}
	return fs, root
}

func WriteTestFile(t *testing.T, root, relPath, content string) {
	t.Helper()

	abs := filepath.Join(root, relPath)
	if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}
	if err := os.WriteFile(abs, []byte(content), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
}
