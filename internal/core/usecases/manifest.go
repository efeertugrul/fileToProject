package usecases

import (
	"fmt"
	"sort"

	"github.com/efeertugrul/fileToProject/internal/core/entities"
	"github.com/efeertugrul/fileToProject/internal/core/ports"
)

const (
	defaultManifestPageSize = 100
	maxManifestPageSize     = 1000
)

type ManifestUsecase struct {
	fileStore ports.FileStore
}

func NewManifestUsecase(fileStore ports.FileStore) *ManifestUsecase {
	return &ManifestUsecase{fileStore: fileStore}
}

func (u *ManifestUsecase) BuildManifest(root string, page, limit int) ([]entities.FileMeta, int, error) {
	if u.fileStore == nil {
		return nil, 0, fmt.Errorf("file store is not configured")
	}

	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = defaultManifestPageSize
	}
	if limit > maxManifestPageSize {
		limit = maxManifestPageSize
	}

	manifest, err := u.fileStore.List(root)
	if err != nil {
		return nil, 0, err
	}

	sort.Slice(manifest, func(i, j int) bool {
		return manifest[i].Path < manifest[j].Path
	})

	start := (page - 1) * limit
	if start >= len(manifest) {
		return []entities.FileMeta{}, len(manifest), nil
	}

	end := start + limit
	if end > len(manifest) {
		end = len(manifest)
	}

	return manifest[start:end], len(manifest), nil
}
