package httpadapter

import (
	"net/http"

	"github.com/efeertugrul/fileToProject/internal/adapters/http/handlers"
)

type RouterDeps struct {
	MCPHandler   *handlers.MCPHandler
	AgentHandler *handlers.AgentHandler
}

func NewRouter(deps RouterDeps) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("api/openapi.yaml", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/yaml")
		http.ServeFile(w, r, "./data.yaml")
	})
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("/readyz", func(w http.ResponseWriter, r *http.Request) {
		WriteJSON(w, http.StatusOK, map[string]string{"status": "ready"})
	})

	mux.HandleFunc("/mcp/v1/manifest", deps.MCPHandler.GetManifest)
	mux.HandleFunc("/mcp/v1/tree", deps.MCPHandler.GetTree)
	mux.HandleFunc("/mcp/v1/files/", deps.MCPHandler.GetFileChunk)
	mux.HandleFunc("/mcp/v1/preview/", deps.MCPHandler.GetPreview)

	if deps.AgentHandler != nil {
		mux.HandleFunc("/agent/v1/dry-run", deps.AgentHandler.DryRun)
		mux.HandleFunc("/agent/v1/plan", deps.AgentHandler.Plan)
		mux.HandleFunc("/agent/v1/execute", deps.AgentHandler.Execute)
		mux.HandleFunc("/agent/v1/status/", deps.AgentHandler.Status)
		mux.HandleFunc("/agent/v1/operations/", deps.AgentHandler.Audit)
	}

	return mux
}
