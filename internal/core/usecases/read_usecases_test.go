package usecases

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/efeertugrul/fileToProject/internal/core/entities"
)

type mockFileStore struct {
	listFn func(root string) ([]entities.FileMeta, error)
	statFn func(path string) (entities.FileMeta, error)
	readFn func(path string, offset, length int64) ([]byte, bool, error)
}

func (m *mockFileStore) List(root string) ([]entities.FileMeta, error) {
	return m.listFn(root)
}

func (m *mockFileStore) Stat(path string) (entities.FileMeta, error) {
	return m.statFn(path)
}

func (m *mockFileStore) Read(path string, offset, length int64) ([]byte, bool, error) {
	return m.readFn(path, offset, length)
}

func TestBuildManifestPagination(t *testing.T) {
	now := time.Now()
	store := &mockFileStore{
		listFn: func(root string) ([]entities.FileMeta, error) {
			return []entities.FileMeta{
				{Path: "c.txt", MTime: now},
				{Path: "a.txt", MTime: now},
				{Path: "b.txt", MTime: now},
			}, nil
		},
	}

	uc := NewManifestUsecase(store)
	page, total, err := uc.BuildManifest(".", 1, 2)
	if err != nil {
		t.Fatalf("BuildManifest() error = %v", err)
	}
	if total != 3 {
		t.Fatalf("expected total=3, got %d", total)
	}
	if len(page) != 2 || page[0].Path != "a.txt" || page[1].Path != "b.txt" {
		t.Fatalf("unexpected page result: %#v", page)
	}
}

func TestReadFileChunk(t *testing.T) {
	store := &mockFileStore{
		statFn: func(path string) (entities.FileMeta, error) {
			return entities.FileMeta{Path: path, Size: 11}, nil
		},
		readFn: func(path string, offset, length int64) ([]byte, bool, error) {
			return []byte("hello"), true, nil
		},
	}

	uc := NewReadFileUsecase(store, 8)
	content, more, meta, err := uc.ReadFileChunk("file.txt", 0, 5)
	if err != nil {
		t.Fatalf("ReadFileChunk() error = %v", err)
	}
	if string(content) != "hello" || !more || meta.Path != "file.txt" {
		t.Fatalf("unexpected result: content=%q more=%v meta=%#v", string(content), more, meta)
	}
}

func TestReadFileChunkLengthLimit(t *testing.T) {
	store := &mockFileStore{
		statFn: func(path string) (entities.FileMeta, error) { return entities.FileMeta{}, nil },
		readFn: func(path string, offset, length int64) ([]byte, bool, error) {
			return nil, false, nil
		},
	}

	uc := NewReadFileUsecase(store, 4)
	if _, _, _, err := uc.ReadFileChunk("file.txt", 0, 9); err == nil {
		t.Fatal("expected max chunk size validation error")
	}
}

func TestPreviewFileTruncatesByLines(t *testing.T) {
	store := &mockFileStore{
		statFn: func(path string) (entities.FileMeta, error) {
			return entities.FileMeta{Path: path}, nil
		},
		readFn: func(path string, offset, length int64) ([]byte, bool, error) {
			return []byte("line1\nline2\nline3"), false, nil
		},
	}

	readUC := NewReadFileUsecase(store, 1024)
	previewUC := NewPreviewUsecase(readUC)

	preview, truncated, err := previewUC.PreviewFile("file.txt", 2)
	if err != nil {
		t.Fatalf("PreviewFile() error = %v", err)
	}
	if preview != "line1\nline2" {
		t.Fatalf("unexpected preview: %q", preview)
	}
	if !truncated {
		t.Fatal("expected preview to be truncated")
	}
}

func TestBuildManifestPropagatesErrors(t *testing.T) {
	store := &mockFileStore{
		listFn: func(root string) ([]entities.FileMeta, error) {
			return nil, errors.New("list failed")
		},
	}

	uc := NewManifestUsecase(store)
	_, _, err := uc.BuildManifest(".", 1, 10)
	if err == nil || !strings.Contains(err.Error(), "list failed") {
		t.Fatalf("expected propagated list error, got %v", err)
	}
}
