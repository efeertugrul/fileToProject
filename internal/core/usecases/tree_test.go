package usecases

import (
	"strings"
	"testing"
)

func TestParseTreeText(t *testing.T) {
	input := strings.Join([]string{
		"example/",
		"│── LICENSE",
		"│── cmd/",
		"│   │── main.go",
		"│── internal/",
		"│   │── first.go",
	}, "\n")

	uc := NewTreeUsecase(nil)
	root, err := uc.ParseTreeText(input)
	if err != nil {
		t.Fatalf("ParseTreeText() error = %v", err)
	}

	if len(root.Children) != 1 {
		t.Fatalf("expected 1 top-level node, got %d", len(root.Children))
	}

	example := root.Children[0]
	if !example.IsDir || example.Name != "example" {
		t.Fatalf("expected directory 'example', got name=%q isDir=%v", example.Name, example.IsDir)
	}

	if len(example.Children) != 3 {
		t.Fatalf("expected 3 children under example, got %d", len(example.Children))
	}
}

func TestRenderTree(t *testing.T) {
	input := strings.Join([]string{
		"project/",
		"│── cmd/",
		"│   │── main.go",
		"│── README.md",
	}, "\n")

	uc := NewTreeUsecase(nil)
	root, err := uc.ParseTreeText(input)
	if err != nil {
		t.Fatalf("ParseTreeText() error = %v", err)
	}

	rendered := uc.RenderTree(root)
	if !strings.Contains(rendered, "project/") {
		t.Fatalf("rendered tree missing project directory: %q", rendered)
	}
	if !strings.Contains(rendered, "main.go") {
		t.Fatalf("rendered tree missing nested file: %q", rendered)
	}
}
