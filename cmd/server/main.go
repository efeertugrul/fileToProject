package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/efeertugrul/fileToProject/internal/config"
	"github.com/efeertugrul/fileToProject/internal/server"
)

func main() {
	cfg := config.LoadFromEnv()

	flag.StringVar(&cfg.ListenAddr, "listen", cfg.ListenAddr, "HTTP listen address")
	flag.StringVar(&cfg.Workspace, "workspace", cfg.Workspace, "Workspace root")
	flag.Int64Var(&cfg.MaxChunkSize, "max-chunk-size", cfg.MaxChunkSize, "Maximum file chunk size in bytes")
	flag.Int64Var(&cfg.MaxRequestBodySize, "max-request-body-size", cfg.MaxRequestBodySize, "Maximum request body size in bytes")
	flag.IntVar(&cfg.RateLimitPerMinute, "rate-limit-per-minute", cfg.RateLimitPerMinute, "Maximum requests per minute per client")
	flag.Parse()

	srv, err := server.New(cfg)
	if err != nil {
		log.Fatalf("server initialization failed: %v", err)
	}

	errCh := make(chan error, 1)
	go func() {
		errCh <- srv.Run()
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	select {
	case sig := <-sigCh:
		log.Printf("received signal %s, shutting down...", sig)
	case err := <-errCh:
		log.Fatalf("server stopped: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("server shutdown failed: %v", err)
	}
}
