package server

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/efeertugrul/fileToProject/internal/adapters/audit"
	"github.com/efeertugrul/fileToProject/internal/adapters/auth"
	"github.com/efeertugrul/fileToProject/internal/adapters/filesystem"
	httpadapter "github.com/efeertugrul/fileToProject/internal/adapters/http"
	"github.com/efeertugrul/fileToProject/internal/adapters/http/handlers"
	"github.com/efeertugrul/fileToProject/internal/adapters/logger"
	"github.com/efeertugrul/fileToProject/internal/config"
	"github.com/efeertugrul/fileToProject/internal/core/usecases"
)

type Server struct {
	httpServer *http.Server
}

func New(cfg config.Config) (*Server, error) {
	localFS, err := filesystem.NewLocalFS(cfg.Workspace, cfg.DenyList)
	if err != nil {
		return nil, fmt.Errorf("initialize filesystem: %w", err)
	}

	treeUsecase := usecases.NewTreeUsecase(localFS)
	manifestUsecase := usecases.NewManifestUsecase(localFS)
	readFileUsecase := usecases.NewReadFileUsecase(localFS, cfg.MaxChunkSize)
	previewUsecase := usecases.NewPreviewUsecase(readFileUsecase)

	mcpHandler := handlers.NewMCPHandler(
		manifestUsecase,
		treeUsecase,
		readFileUsecase,
		previewUsecase,
	)
	auditLogger := audit.NewInMemoryAuditLogger()
	planApplier := filesystem.NewPlanApplier(localFS)
	agentUsecase := usecases.NewAgentUsecase(treeUsecase, nil, auditLogger, planApplier)
	agentHandler := handlers.NewAgentHandler(agentUsecase, auditLogger)

	router := httpadapter.NewRouter(httpadapter.RouterDeps{
		MCPHandler:   mcpHandler,
		AgentHandler: agentHandler,
	})

	apiKeyAuth := auth.NewAPIKeyAuth(cfg.APIKeys)
	appLogger := logger.New(nil)
	handler := httpadapter.APIKeyMiddleware(apiKeyAuth)(router)
	handler = httpadapter.RateLimitMiddleware(cfg.RateLimitPerMinute)(handler)
	handler = httpadapter.MaxBodyBytesMiddleware(cfg.MaxRequestBodySize)(handler)
	handler = httpadapter.LoggingMiddleware(appLogger.Logger)(handler)

	httpServer := &http.Server{
		Addr:              cfg.ListenAddr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	return &Server{httpServer: httpServer}, nil
}

func (s *Server) Run() error {
	return s.httpServer.ListenAndServe()
}

func (s *Server) Shutdown(ctx context.Context) error {
	return s.httpServer.Shutdown(ctx)
}
