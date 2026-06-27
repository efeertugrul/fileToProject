package entities

import "time"

type FileMeta struct {
	Path     string    `json:"path"`
	Size     int64     `json:"size"`
	MTime    time.Time `json:"mtime"`
	Sha256   string    `json:"sha256,omitempty"`
	IsBinary bool      `json:"is_binary"`
}
