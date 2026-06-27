package usecases

import (
	"fmt"

	"github.com/efeertugrul/fileToProject/internal/core/entities"
	"github.com/efeertugrul/fileToProject/internal/core/ports"
)

const defaultMaxChunkSize int64 = 64 * 1024

type ReadFileUsecase struct {
	fileStore    ports.FileStore
	maxChunkSize int64
}

func NewReadFileUsecase(fileStore ports.FileStore, maxChunkSize int64) *ReadFileUsecase {
	if maxChunkSize <= 0 {
		maxChunkSize = defaultMaxChunkSize
	}
	return &ReadFileUsecase{
		fileStore:    fileStore,
		maxChunkSize: maxChunkSize,
	}
}

func (u *ReadFileUsecase) ReadFileChunk(path string, offset, length int64) ([]byte, bool, entities.FileMeta, error) {
	if u.fileStore == nil {
		return nil, false, entities.FileMeta{}, fmt.Errorf("file store is not configured")
	}
	if offset < 0 {
		return nil, false, entities.FileMeta{}, fmt.Errorf("offset must be >= 0")
	}
	if length <= 0 {
		length = u.maxChunkSize
	}
	if length > u.maxChunkSize {
		return nil, false, entities.FileMeta{}, fmt.Errorf("length exceeds max chunk size (%d)", u.maxChunkSize)
	}

	meta, err := u.fileStore.Stat(path)
	if err != nil {
		return nil, false, entities.FileMeta{}, err
	}

	content, more, err := u.fileStore.Read(path, offset, length)
	if err != nil {
		return nil, false, entities.FileMeta{}, err
	}

	return content, more, meta, nil
}
