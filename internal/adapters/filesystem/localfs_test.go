package filesystem

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/efeertugrul/fileToProject/internal/core/entities"
	"github.com/efeertugrul/fileToProject/internal/core/usecases"
)

func TestSanitizerRejectsTraversal(t *testing.T) {
	s, err := NewSanitizer(t.TempDir(), nil)
	if err != nil {
		t.Fatalf("NewSanitizer() error = %v", err)
	}

	if _, err := s.Resolve("../outside"); err == nil {
		t.Fatal("expected traversal path to be rejected")
	}
}

func TestBuildTreeSkipsDeniedDirectories(t *testing.T) {
	fs, root := NewTempLocalFS(t)
	WriteTestFile(t, root, "src/main.go", "package main")
	WriteTestFile(t, root, ".git/config", "ignored")

	tree, err := fs.BuildTree(".")
	if err != nil {
		t.Fatalf("BuildTree() error = %v", err)
	}

	if tree == nil {
		t.Fatal("expected non-nil tree")
	}

	if containsPath(tree, ".git") {
		t.Fatal("expected .git to be excluded from tree")
	}
}

func TestReadChunk(t *testing.T) {
	fs, root := NewTempLocalFS(t)
	content := "hello world"
	WriteTestFile(t, root, "docs/file.txt", content)

	chunk, more, err := fs.Read("docs/file.txt", 0, 5)
	if err != nil {
		t.Fatalf("Read() error = %v", err)
	}
	if string(chunk) != "hello" {
		t.Fatalf("expected chunk 'hello', got %q", string(chunk))
	}
	if !more {
		t.Fatal("expected more=true for partial read")
	}
}

func TestCreateFromTree(t *testing.T) {
	fs, root := NewTempLocalFS(t)
	treeText := "demo/\n│── README.md\n│── cmd/\n│   │── main.go"
	uc := usecases.NewTreeUsecase(nil)
	tree, err := uc.ParseTreeText(treeText)
	if err != nil {
		t.Fatalf("ParseTreeText() error = %v", err)
	}

	if err := fs.CreateFromTree(".", tree); err != nil {
		t.Fatalf("CreateFromTree() error = %v", err)
	}

	if _, err := os.Stat(filepath.Join(root, "demo", "README.md")); err != nil {
		t.Fatalf("expected README.md to be created: %v", err)
	}
}

func TestCreateFromTreeWithRelativeBase(t *testing.T) {
	fs, root := NewTempLocalFS(t)
	treeText := "demo/\n│── README.md\n│── cmd/\n│   │── main.go"
	uc := usecases.NewTreeUsecase(nil)
	tree, err := uc.ParseTreeText(treeText)
	if err != nil {
		t.Fatalf("ParseTreeText() error = %v", err)
	}

	if err := fs.CreateFromTree("out/nested", tree); err != nil {
		t.Fatalf("CreateFromTree() error = %v", err)
	}

	if _, err := os.Stat(filepath.Join(root, "out", "nested", "demo", "cmd", "main.go")); err != nil {
		t.Fatalf("expected nested main.go to be created: %v", err)
	}
}

func TestCreateFromTreeRejectsTraversalBase(t *testing.T) {
	fs, _ := NewTempLocalFS(t)
	treeText := "demo/\n│── README.md"
	uc := usecases.NewTreeUsecase(nil)
	tree, err := uc.ParseTreeText(treeText)
	if err != nil {
		t.Fatalf("ParseTreeText() error = %v", err)
	}

	if err := fs.CreateFromTree("../outside", tree); err == nil {
		t.Fatal("expected traversal base path to be rejected")
	}
}

func TestCreateFromTreeWithWorkspacePrefixLikeBase(t *testing.T) {
	fs, root := NewTempLocalFS(t)
	treeText := "app/\n│── file.txt"
	uc := usecases.NewTreeUsecase(nil)
	tree, err := uc.ParseTreeText(treeText)
	if err != nil {
		t.Fatalf("ParseTreeText() error = %v", err)
	}

	if err := fs.CreateFromTree("workspace-root-like-prefix", tree); err != nil {
		t.Fatalf("CreateFromTree() error = %v", err)
	}

	if _, err := os.Stat(filepath.Join(root, "workspace-root-like-prefix", "app", "file.txt")); err != nil {
		t.Fatalf("expected file.txt to be created under prefix-like base: %v", err)
	}
}

func containsPath(node *entities.Node, target string) bool {
	if node == nil {
		return false
	}
	if node.Name == target || node.Path == target {
		return true
	}
	for _, child := range node.Children {
		if containsPath(child, target) {
			return true
		}
	}
	return false
}
