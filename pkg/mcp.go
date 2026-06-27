package mcp

import "time"

type FileMeta struct {
	Path     string    `json:"path"`
	Size     int64     `json:"size"`
	MTime    time.Time `json:"mtime"`
	Sha256   string    `json:"sha256,omitempty"`
	IsBinary bool      `json:"is_binary"`
}

type TreeNode struct {
	Name     string     `json:"name"`
	Path     string     `json:"path"`
	IsDir    bool       `json:"is_dir"`
	Depth    int        `json:"depth"`
	Children []TreeNode `json:"children,omitempty"`
}

type ManifestResponse struct {
	Root  string     `json:"root"`
	Page  int        `json:"page"`
	Limit int        `json:"limit"`
	Total int        `json:"total"`
	Items []FileMeta `json:"items"`
}

type ChunkResponse struct {
	Path          string   `json:"path"`
	Offset        int64    `json:"offset"`
	Length        int64    `json:"length"`
	More          bool     `json:"more"`
	Meta          FileMeta `json:"meta"`
	Encoding      string   `json:"encoding"`
	ContentBase64 string   `json:"content_base64"`
}
