package server_test

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/thragg-project/rag-mcp-service/internal/clients"
	"github.com/thragg-project/rag-mcp-service/internal/core"
	"github.com/thragg-project/rag-mcp-service/internal/server"
)

func TestMCPTools(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/v1/projects":
			if r.Method != http.MethodGet {
				t.Errorf("manager method = %s", r.Method)
			}
			_, _ = io.WriteString(
				w,
				`[{"id":1,"name":"Support","storage":{"id":3},"dataSources":[{"credentials":{"token":"private"}}]},{"id":2,"name":"Unconfigured","storage":null}]`,
			)
		case "/api/v1/search":
			if r.Method != http.MethodPost {
				t.Errorf("search method = %s", r.Method)
			}
			var req core.SearchRequest
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				t.Errorf("decode search request: %v", err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			if req.Query == "fail" {
				w.WriteHeader(http.StatusBadGateway)
				return
			}
			if req.Query != "password" || len(req.StorageIDs) != 1 || req.StorageIDs[0] != 3 ||
				req.Limit == nil ||
				*req.Limit != 1 {
				t.Errorf("unexpected search request: %+v", req)
			}
			_, _ = io.WriteString(
				w,
				`{"results":[{"storage_id":3,"matches":[{"point_id":"id","score":0.9,"text":"Reset your password","metadata":{"bucket":"internal-bucket"}}]}]}`,
			)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer upstream.Close()

	log := slog.New(slog.DiscardHandler)
	mcpServer := httptest.NewServer(server.NewMCPHandler(
		clients.NewManager(upstream.URL, upstream.Client()),
		clients.NewSearchEngine(upstream.URL, upstream.Client()),
		log,
	))
	defer mcpServer.Close()

	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "1"}, nil)
	session, err := client.Connect(ctx, &mcp.StreamableClientTransport{
		Endpoint: mcpServer.URL + server.MCPPath,
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := session.Close(); err != nil {
			t.Errorf("close MCP session: %v", err)
		}
	}()

	tools, err := session.ListTools(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(tools.Tools) != 2 || tools.Tools[0].Name != "list_knowledge_bases" ||
		tools.Tools[1].Name != "search" {
		t.Fatalf("unexpected tools: %+v", tools.Tools)
	}

	listed, err := session.CallTool(
		ctx,
		&mcp.CallToolParams{Name: "list_knowledge_bases", Arguments: map[string]any{}},
	)
	if err != nil || listed.IsError {
		t.Fatalf("list: %+v, %v", listed, err)
	}
	data, err := json.Marshal(listed.StructuredContent)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `"storage_id":3`) ||
		!strings.Contains(string(data), `"name":"Support"`) ||
		strings.Contains(string(data), "private") ||
		strings.Contains(string(data), "Unconfigured") {
		t.Fatalf("unexpected list: %s", data)
	}

	result, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name:      "search",
		Arguments: map[string]any{"query": "password", "storage_ids": []int64{3}, "limit": 1},
	})
	if err != nil || result.IsError {
		t.Fatalf("search: %+v, %v", result, err)
	}
	data, err = json.Marshal(result.StructuredContent)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "Reset your password") ||
		strings.Contains(string(data), "internal-bucket") {
		t.Fatalf("unexpected search result: %s", data)
	}

	failed, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name: "search", Arguments: map[string]any{"query": "fail", "storage_ids": []int64{3}},
	})
	if err != nil || !failed.IsError {
		t.Fatalf("expected tool error: %+v, %v", failed, err)
	}
}
