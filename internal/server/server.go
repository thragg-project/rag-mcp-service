package server

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"strconv"
	"time"

	"github.com/thragg-project/rag-mcp-service/internal/heartbeat"
	"github.com/thragg-project/rag-mcp-service/pkg/probes"
)

const shutdownTimeout = 10 * time.Second

func RunServer(
	ctx context.Context,
	host string,
	apiPort, healthcheckPort int,
	appProbes *probes.Probes,
	manager KnowledgeBaseLister,
	search Searcher,
	log *slog.Logger,
) error {
	apiServer := &http.Server{
		Addr:              net.JoinHostPort(host, strconv.Itoa(apiPort)),
		Handler:           NewMCPHandler(manager, search, log),
		ReadHeaderTimeout: 5 * time.Second,
		ErrorLog:          slog.NewLogLogger(log.Handler(), slog.LevelError),
	}
	probesServer := heartbeat.NewProbesServer(host, healthcheckPort, appProbes)
	appProbes.Heartbeat(ctx)

	errCh := make(chan error, 2)

	go func() {
		log.InfoContext(
			ctx,
			"api server started",
			slog.String("host", host),
			slog.Int("port", apiPort),
		)
		if err := apiServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- fmt.Errorf("api server: %w", err)
		}
	}()

	go func() {
		log.InfoContext(
			ctx,
			"probes server started",
			slog.String("host", host),
			slog.Int("port", healthcheckPort),
		)
		if err := probesServer.Start(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- fmt.Errorf("probes server: %w", err)
		}
	}()

	select {
	case <-ctx.Done():
		log.InfoContext(ctx, "shutdown requested")
		return shutdown(apiServer, probesServer)
	case err := <-errCh:
		return errors.Join(err, shutdown(apiServer, probesServer))
	}
}

func shutdown(apiServer *http.Server, probesServer heartbeat.ProbesServer) error {
	ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	return errors.Join(
		apiServer.Shutdown(ctx),
		probesServer.Shutdown(ctx),
	)
}
