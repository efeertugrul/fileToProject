package filesystem

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/efeertugrul/fileToProject/internal/core/entities"
)

type LocalFS struct {
	sanitizer *Sanitizer
}

func NewLocalFS(workspaceRoot string, denyList []string) (*LocalFS, error) {
	sanitizer, err := NewSanitizer(workspaceRoot, denyList)
	if err != nil {
		return nil, err
	}
	return &LocalFS{sanitizer: sanitizer}, nil
}

func (l *LocalFS) Stat(path string) (entities.FileMeta, error) {
	absPath, err := l.sanitizer.Resolve(path)
	if err != nil {
		return entities.FileMeta{}, err
	}

	info, err := os.Stat(absPath)
	if err != nil {
		return entities.FileMeta{}, err
	}

	relPath, err := filepath.Rel(l.sanitizer.WorkspaceRoot(), absPath)
	if err != nil {
		return entities.FileMeta{}, fmt.Errorf("derive relative path: %w", err)
	}

	meta := entities.FileMeta{
		Path:  filepath.ToSlash(relPath),
		Size:  info.Size(),
		MTime: info.ModTime(),
	}

	if !info.IsDir() {
		sum, isBinary, err := fileHashAndBinary(absPath)
		if err != nil {
			return entities.FileMeta{}, err
		}
		meta.Sha256 = sum
		meta.IsBinary = isBinary
	}

	return meta, nil
}

func (l *LocalFS) List(root string) ([]entities.FileMeta, error) {
	absRoot, err := l.sanitizer.Resolve(root)
	if err != nil {
		return nil, err
	}

	metas := make([]entities.FileMeta, 0)
	err = filepath.WalkDir(absRoot, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}

		rel, err := filepath.Rel(l.sanitizer.WorkspaceRoot(), path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)

		if rel != "." && l.sanitizer.ContainsDeniedSegment(rel) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		info, err := d.Info()
		if err != nil {
			return err
		}

		meta := entities.FileMeta{
			Path:  rel,
			Size:  info.Size(),
			MTime: info.ModTime(),
		}

		if !d.IsDir() {
			sum, isBinary, err := fileHashAndBinary(path)
			if err != nil {
				return err
			}
			meta.Sha256 = sum
			meta.IsBinary = isBinary
		}

		metas = append(metas, meta)
		return nil
	})
	if err != nil {
		return nil, err
	}

	return metas, nil
}

func (l *LocalFS) Read(path string, offset, length int64) ([]byte, bool, error) {
	if offset < 0 || length < 0 {
		return nil, false, fmt.Errorf("offset and length must be >= 0")
	}

	absPath, err := l.sanitizer.Resolve(path)
	if err != nil {
		return nil, false, err
	}

	f, err := os.Open(absPath)
	if err != nil {
		return nil, false, err
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return nil, false, err
	}

	if info.IsDir() {
		return nil, false, fmt.Errorf("path %q is a directory", path)
	}

	if _, err := f.Seek(offset, io.SeekStart); err != nil {
		return nil, false, err
	}

	buf := make([]byte, length)
	n, readErr := io.ReadFull(f, buf)
	if readErr != nil && readErr != io.EOF && readErr != io.ErrUnexpectedEOF {
		return nil, false, readErr
	}

	content := buf[:n]
	more := offset+int64(n) < info.Size()
	return content, more, nil
}

func (l *LocalFS) BuildTree(root string) (*entities.Node, error) {
	absRoot, err := l.sanitizer.Resolve(root)
	if err != nil {
		return nil, err
	}
	return l.buildTreeFromAbs(absRoot, 0)
}

func (l *LocalFS) CreateFromTree(basePath string, root *entities.Node) error {
	if root == nil {
		return nil
	}

	absBase, err := l.sanitizer.Resolve(basePath)
	if err != nil {
		return err
	}
	relBase, err := filepath.Rel(l.sanitizer.WorkspaceRoot(), absBase)
	if err != nil {
		return fmt.Errorf("derive relative base path: %w", err)
	}
	if relBase == "." {
		relBase = ""
	}

	for _, child := range root.Children {
		if err := l.createNode(relBase, child); err != nil {
			return err
		}
	}
	return nil
}

func (l *LocalFS) buildTreeFromAbs(absPath string, depth int) (*entities.Node, error) {
	rel, err := filepath.Rel(l.sanitizer.WorkspaceRoot(), absPath)
	if err != nil {
		return nil, fmt.Errorf("derive relative path: %w", err)
	}
	rel = filepath.ToSlash(rel)

	if rel != "." && l.sanitizer.ContainsDeniedSegment(rel) {
		return nil, nil
	}

	info, err := os.Stat(absPath)
	if err != nil {
		return nil, err
	}

	name := filepath.Base(absPath)
	if rel == "." {
		name = "."
	}

	node := &entities.Node{
		Name:  name,
		Path:  rel,
		IsDir: info.IsDir(),
		Depth: depth,
	}

	if !info.IsDir() {
		return node, nil
	}

	entries, err := os.ReadDir(absPath)
	if err != nil {
		return nil, err
	}

	for _, entry := range entries {
		childAbs := filepath.Join(absPath, entry.Name())
		childNode, err := l.buildTreeFromAbs(childAbs, depth+1)
		if err != nil {
			return nil, err
		}
		if childNode == nil {
			continue
		}
		node.Children = append(node.Children, childNode)
	}

	return node, nil
}

func (l *LocalFS) createNode(relBase string, node *entities.Node) error {
	relTarget := filepath.Clean(filepath.Join(relBase, node.Name))
	targetPath, err := l.sanitizer.Resolve(relTarget)
	if err != nil {
		return err
	}

	if node.IsDir {
		if err := os.MkdirAll(targetPath, 0o755); err != nil {
			return err
		}
		for _, child := range node.Children {
			if err := l.createNode(relTarget, child); err != nil {
				return err
			}
		}
		return nil
	}

	if err := os.MkdirAll(filepath.Dir(targetPath), 0o755); err != nil {
		return err
	}

	f, err := os.Create(targetPath)
	if err != nil {
		return err
	}
	return f.Close()
}

func fileHashAndBinary(path string) (string, bool, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", false, err
	}
	defer f.Close()

	hasher := sha256.New()
	reader := io.TeeReader(f, hasher)

	const sniffLimit = 4096
	sniff := make([]byte, sniffLimit)
	n, readErr := io.ReadFull(reader, sniff)
	if readErr != nil && readErr != io.EOF && readErr != io.ErrUnexpectedEOF {
		return "", false, readErr
	}

	isBinary := bytesContainNUL(sniff[:n])
	if _, err := io.Copy(hasher, reader); err != nil {
		return "", false, err
	}

	return hex.EncodeToString(hasher.Sum(nil)), isBinary, nil
}

func bytesContainNUL(data []byte) bool {
	for _, b := range data {
		if b == 0 {
			return true
		}
	}
	return false
}
