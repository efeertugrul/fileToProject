package usecases

import (
	"fmt"
	"strings"
)

const defaultPreviewMaxLines = 200

type PreviewUsecase struct {
	readFileUsecase *ReadFileUsecase
}

func NewPreviewUsecase(readFileUsecase *ReadFileUsecase) *PreviewUsecase {
	return &PreviewUsecase{readFileUsecase: readFileUsecase}
}

func (u *PreviewUsecase) PreviewFile(path string, maxLines int) (string, bool, error) {
	if u.readFileUsecase == nil {
		return "", false, fmt.Errorf("read file usecase is not configured")
	}

	if maxLines <= 0 {
		maxLines = defaultPreviewMaxLines
	}

	content, more, _, err := u.readFileUsecase.ReadFileChunk(path, 0, u.readFileUsecase.maxChunkSize)
	if err != nil {
		return "", false, err
	}

	text := string(content)
	lines := strings.Split(text, "\n")
	if len(lines) > maxLines {
		lines = lines[:maxLines]
		more = true
	}

	return strings.Join(lines, "\n"), more, nil
}
