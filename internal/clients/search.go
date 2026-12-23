package clients

import (
	"context"
	"net"
	"net/http"
	"net/url"

	"github.com/thragg-project/rag-mcp-service/internal/core"
)

type SearchEngine struct{ endpoint }

func NewSearchEngine(baseURL string, client *http.Client) *SearchEngine {
	return &SearchEngine{newEndpoint("rag-search-engine", baseURL, client)}
}

func (s *SearchEngine) Search(
	ctx context.Context,
	request core.SearchRequest,
) (core.SearchResponse, error) {
	var result core.SearchResponse
	err := s.request(ctx, http.MethodPost, "/api/v1/search", request, &result)
	return result, err
}

// Check tests connectivity without running a search or generating embeddings.
func (s *SearchEngine) Check(ctx context.Context) error {
	u, err := url.Parse(s.baseURL)
	if err != nil {
		return err
	}
	port := u.Port()
	if port == "" {
		port = "80"
		if u.Scheme == "https" {
			port = "443"
		}
	}
	var dialer net.Dialer
	conn, err := dialer.DialContext(ctx, "tcp", net.JoinHostPort(u.Hostname(), port))
	if err != nil {
		return err
	}
	return conn.Close()
}
