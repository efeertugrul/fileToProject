package entities

type ActionType string

const (
	ActionCreateDir  ActionType = "create_dir"
	ActionCreateFile ActionType = "create_file"
	ActionWriteFile  ActionType = "write_file"
	ActionDeletePath ActionType = "delete_path"
)

type Action struct {
	Type    ActionType `json:"type"`
	Path    string     `json:"path"`
	Content string     `json:"content,omitempty"`
}
