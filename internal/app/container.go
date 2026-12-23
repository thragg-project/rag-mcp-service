package app

import (
	"net/http"

	"github.com/thragg-project/rag-mcp-service/internal/clients"
	"github.com/thragg-project/rag-mcp-service/internal/heartbeat"
	"github.com/thragg-project/rag-mcp-service/pkg/probes"
)

type Container struct {
	Probes     *probes.Probes
	Manager    *clients.Manager
	Search     *clients.SearchEngine
	httpClient *http.Client
}

func NewContainer(cfg Config) Container {
	client := &http.Client{Timeout: cfg.Upstream.Timeout}
	manager := clients.NewManager(cfg.Upstream.ManagerURL, client)
	search := clients.NewSearchEngine(cfg.Upstream.SearchURL, client)
	return Container{
		Probes:     heartbeat.NewProbes(manager, search),
		Manager:    manager,
		Search:     search,
		httpClient: client,
	}
}

func (c Container) Close() {
	c.httpClient.CloseIdleConnections()
}
