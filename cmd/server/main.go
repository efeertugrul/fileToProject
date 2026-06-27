package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/efeertugrul/fileToProject/internal/config"
	"github.com/efeertugrul/fileToProject/internal/server"
)

func main() {
	cfg := config.LoadFromEnv()

	var (
		denyList     string
		denyListFile string
	)

	flag.StringVar(&denyListFile, "deny-list-file", denyListFile, "file that includes list of file or directory names to deny")
	flag.StringVar(&denyList, "deny-list", denyList, "list of file or directory names to deny")
	flag.StringVar(&cfg.ListenAddr, "listen", cfg.ListenAddr, "HTTP listen address")
	flag.StringVar(&cfg.Workspace, "workspace", cfg.Workspace, "Workspace root")
	flag.Int64Var(&cfg.MaxChunkSize, "max-chunk-size", cfg.MaxChunkSize, "Maximum file chunk size in bytes")
	flag.Int64Var(&cfg.MaxRequestBodySize, "max-request-body-size", cfg.MaxRequestBodySize, "Maximum request body size in bytes")
	flag.IntVar(&cfg.RateLimitPerMinute, "rate-limit-per-minute", cfg.RateLimitPerMinute, "Maximum requests per minute per client")
	flag.Parse()

	if denyList != "" {
		cfg.DenyList = strings.Split(denyList, ",")
	}

	if denyListFile != "" {
		if strings.Contains(denyListFile, "~") {
			homeDir, err := os.UserHomeDir()
			if err != nil {
				log.Fatalf("failed to get home directory: %v", err)
			}

			denyListFile = strings.Replace(denyListFile, "~", homeDir, 1)
		}
		fileContent, err := os.ReadFile(denyListFile)
		if err != nil {
			log.Fatalf("failed to read deny list file: %v", err)
		}

		cfg.DenyList = strings.Split(string(fileContent), "\n")
	}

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
