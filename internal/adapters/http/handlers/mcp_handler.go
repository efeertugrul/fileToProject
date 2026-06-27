package handlers

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/efeertugrul/fileToProject/internal/core/usecases"
)

type MCPHandler struct {
	manifestUsecase *usecases.ManifestUsecase
	treeUsecase     *usecases.TreeUsecase
	readFileUsecase *usecases.ReadFileUsecase
	previewUsecase  *usecases.PreviewUsecase
}

func NewMCPHandler(
	manifestUsecase *usecases.ManifestUsecase,
	treeUsecase *usecases.TreeUsecase,
	readFileUsecase *usecases.ReadFileUsecase,
	previewUsecase *usecases.PreviewUsecase,
) *MCPHandler {
	return &MCPHandler{
		manifestUsecase: manifestUsecase,
		treeUsecase:     treeUsecase,
		readFileUsecase: readFileUsecase,
		previewUsecase:  previewUsecase,
	}
}

func (h *MCPHandler) GetManifest(w http.ResponseWriter, r *http.Request) {
	root := queryOrDefault(r, "root", ".")
	page := intQueryOrDefault(r, "page", 1)
	limit := intQueryOrDefault(r, "limit", 100)

	items, total, err := h.manifestUsecase.BuildManifest(root, page, limit)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"root":  root,
		"page":  page,
		"limit": limit,
		"total": total,
		"items": items,
	})
}

func (h *MCPHandler) GetTree(w http.ResponseWriter, r *http.Request) {
	root := queryOrDefault(r, "root", ".")
	node, err := h.treeUsecase.BuildTree(root)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"root": root,
		"tree": node,
	})
}

func (h *MCPHandler) GetFileChunk(w http.ResponseWriter, r *http.Request) {
	rawPath := strings.TrimPrefix(r.URL.Path, "/mcp/v1/files/")
	path, err := decodePath(rawPath)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid file path")
		return
	}

	offset := int64QueryOrDefault(r, "offset", 0)
	length := int64QueryOrDefault(r, "length", 64*1024)
	content, more, meta, err := h.readFileUsecase.ReadFileChunk(path, offset, length)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"path":           path,
		"offset":         offset,
		"length":         length,
		"more":           more,
		"meta":           meta,
		"encoding":       "base64",
		"content_base64": base64.StdEncoding.EncodeToString(content),
	})
}

func (h *MCPHandler) GetPreview(w http.ResponseWriter, r *http.Request) {
	rawPath := strings.TrimPrefix(r.URL.Path, "/mcp/v1/preview/")
	path, err := decodePath(rawPath)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid file path")
		return
	}

	lines := intQueryOrDefault(r, "lines", 200)
	preview, truncated, err := h.previewUsecase.PreviewFile(path, lines)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"path":      path,
		"lines":     lines,
		"truncated": truncated,
		"content":   preview,
	})
}

func queryOrDefault(r *http.Request, key, fallback string) string {
	v := strings.TrimSpace(r.URL.Query().Get(key))
	if v == "" {
		return fallback
	}
	return v
}

func intQueryOrDefault(r *http.Request, key string, fallback int) int {
	raw := strings.TrimSpace(r.URL.Query().Get(key))
	if raw == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(raw)
	if err != nil || parsed <= 0 {
		return fallback
	}
	return parsed
}

func int64QueryOrDefault(r *http.Request, key string, fallback int64) int64 {
	raw := strings.TrimSpace(r.URL.Query().Get(key))
	if raw == "" {
		return fallback
	}
	parsed, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || parsed < 0 {
		return fallback
	}
	return parsed
}

func decodePath(raw string) (string, error) {
	decoded, err := url.PathUnescape(strings.TrimPrefix(raw, "/"))
	if err != nil {
		return "", err
	}
	return decoded, nil
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
