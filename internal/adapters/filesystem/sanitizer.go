package filesystem

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
)

var defaultDenyList = []string{
	".git",
	".env",
	"id_rsa",
	"id_dsa",
	"id_ecdsa",
	"id_ed25519",
	".aws",
}

type Sanitizer struct {
	workspaceRoot string
	denySet       map[string]struct{}
}

func NewSanitizer(workspaceRoot string, denyList []string) (*Sanitizer, error) {
	if strings.TrimSpace(workspaceRoot) == "" {
		return nil, errors.New("workspace root is required")
	}

	absRoot, err := filepath.Abs(workspaceRoot)
	if err != nil {
		return nil, fmt.Errorf("resolve workspace root: %w", err)
	}

	effectiveDenyList := denyList
	if len(effectiveDenyList) == 0 {
		effectiveDenyList = defaultDenyList
	}

	denySet := make(map[string]struct{}, len(effectiveDenyList))
	for _, entry := range effectiveDenyList {
		normalized := strings.TrimSpace(entry)
		if normalized == "" {
			continue
		}
		denySet[strings.ToLower(normalized)] = struct{}{}
	}

	return &Sanitizer{
		workspaceRoot: absRoot,
		denySet:       denySet,
	}, nil
}

func (s *Sanitizer) WorkspaceRoot() string {
	return s.workspaceRoot
}

func (s *Sanitizer) Resolve(path string) (string, error) {
	candidate := filepath.Clean(path)
	if candidate == "." {
		candidate = ""
	}

	joined := filepath.Join(s.workspaceRoot, candidate)
	abs, err := filepath.Abs(joined)
	if err != nil {
		return "", fmt.Errorf("resolve path: %w", err)
	}

	rel, err := filepath.Rel(s.workspaceRoot, abs)
	if err != nil {
		return "", fmt.Errorf("derive relative path: %w", err)
	}

	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("path %q escapes workspace root", path)
	}

	if s.ContainsDeniedSegment(rel) {
		return "", fmt.Errorf("path %q targets denied location", path)
	}

	return abs, nil
}

func (s *Sanitizer) ContainsDeniedSegment(relPath string) bool {
	relPath = filepath.ToSlash(strings.ToLower(filepath.Clean(relPath)))
	if relPath == "." || relPath == "" {
		return false
	}

	segments := strings.Split(relPath, "/")
	for _, segment := range segments {
		if _, denied := s.denySet[segment]; denied {
			return true
		}
	}
	return false
}
