package ports

import "github.com/efeertugrul/fileToProject/internal/core/entities"

type FileStore interface {
	Stat(path string) (entities.FileMeta, error)
	List(root string) ([]entities.FileMeta, error)
	Read(path string, offset, length int64) ([]byte, bool, error)
}
