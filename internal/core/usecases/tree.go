package usecases

import (
	"errors"
	"fmt"
	"strings"

	"github.com/efeertugrul/fileToProject/internal/core/entities"
	"github.com/efeertugrul/fileToProject/internal/core/ports"
)

var filesWithoutExtensions = map[string]struct{}{
	"license": {},
}

type TreeUsecase struct {
	treeBuilder ports.TreeBuilder
}

func NewTreeUsecase(treeBuilder ports.TreeBuilder) *TreeUsecase {
	return &TreeUsecase{treeBuilder: treeBuilder}
}

func (u *TreeUsecase) ParseTreeText(treeText string) (*entities.Node, error) {
	if strings.TrimSpace(treeText) == "" {
		return nil, errors.New("tree text is empty")
	}

	root := &entities.Node{
		Name:  ".",
		Path:  ".",
		IsDir: true,
		Depth: 0,
	}

	var stack []*entities.Node
	stack = append(stack, root)

	for _, rawLine := range strings.Split(treeText, "\n") {
		line := strings.TrimRight(rawLine, " ")
		if line == "" || strings.HasPrefix(strings.TrimSpace(line), "#") {
			continue
		}

		depth, name := parseLine(line)
		if name == "" {
			continue
		}

		for len(stack)-1 > depth {
			stack = stack[:len(stack)-1]
		}
		if len(stack)-1 < depth {
			return nil, fmt.Errorf("invalid tree depth near %q", name)
		}

		parent := stack[len(stack)-1]
		cleanName := strings.TrimSuffix(name, "/")
		node := &entities.Node{
			Name:  cleanName,
			Path:  cleanName,
			IsDir: isDirName(name),
			Depth: depth + 1,
		}
		parent.Children = append(parent.Children, node)

		if node.IsDir {
			stack = append(stack, node)
		}
	}

	return root, nil
}

func (u *TreeUsecase) BuildTree(root string) (*entities.Node, error) {
	if u.treeBuilder == nil {
		return nil, errors.New("tree builder is not configured")
	}
	return u.treeBuilder.BuildTree(root)
}

func (u *TreeUsecase) RenderTree(root *entities.Node) string {
	if root == nil {
		return ""
	}

	var b strings.Builder
	b.WriteString(displayName(root))
	b.WriteByte('\n')

	for idx, child := range root.Children {
		last := idx == len(root.Children)-1
		renderTreeNode(&b, child, "", last)
	}

	return b.String()
}

func parseLine(line string) (int, string) {
	trimmed := strings.TrimSpace(line)
	if !strings.ContainsAny(trimmed, "│├└") {
		return 0, cleanName(trimmed)
	}

	depth := 0
	chars := []rune(line)
	for i := 0; i < len(chars); i++ {
		switch chars[i] {
		case '│':
			depth++
		case '├', '└', ' ', '─', '-':
			continue
		default:
			return depth, cleanName(string(chars[i:]))
		}
	}

	return depth, ""
}

func cleanName(raw string) string {
	name := strings.Split(raw, "#")[0]
	return strings.Trim(name, " ─│├└")
}

func isDirName(name string) bool {
	if strings.HasSuffix(name, "/") {
		return true
	}

	candidate := strings.ToLower(strings.TrimSpace(name))
	if _, ok := filesWithoutExtensions[candidate]; ok {
		return false
	}
	return !strings.Contains(candidate, ".")
}

func renderTreeNode(builder *strings.Builder, node *entities.Node, prefix string, isLast bool) {
	builder.WriteString(prefix)
	if isLast {
		builder.WriteString("└── ")
	} else {
		builder.WriteString("├── ")
	}
	builder.WriteString(displayName(node))
	builder.WriteByte('\n')

	nextPrefix := prefix
	if isLast {
		nextPrefix += "    "
	} else {
		nextPrefix += "│   "
	}

	for idx, child := range node.Children {
		last := idx == len(node.Children)-1
		renderTreeNode(builder, child, nextPrefix, last)
	}
}

func displayName(node *entities.Node) string {
	if node.IsDir && !strings.HasSuffix(node.Name, "/") {
		return node.Name + "/"
	}
	return node.Name
}
