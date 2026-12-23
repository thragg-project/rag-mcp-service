package server

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/thragg-project/rag-mcp-service/internal/build"
	"github.com/thragg-project/rag-mcp-service/internal/core"
)

const MCPPath = "/mcp"

type KnowledgeBaseLister interface {
	ListKnowledgeBases(ctx context.Context) ([]core.KnowledgeBase, error)
}

type Searcher interface {
	Search(ctx context.Context, request core.SearchRequest) (core.SearchResponse, error)
}

type knowledgeBases struct {
	KnowledgeBases []core.KnowledgeBase `json:"knowledge_bases"`
}

func NewMCPHandler(manager KnowledgeBaseLister, search Searcher, log *slog.Logger) http.Handler {
	server := mcp.NewServer(&mcp.Implementation{
		Name: "thragg", Title: "Thragg Knowledge Search", Version: build.Version,
	}, &mcp.ServerOptions{
		Instructions: "Use list_knowledge_bases to discover relevant knowledge bases, then call search with their storage IDs. Search returns matching text fragments ranked by relevance.",
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_knowledge_bases",
		Description: "List knowledge bases with their storage IDs, project names and descriptions where available. Use the IDs to choose where to search.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, knowledgeBases, error) {
		bases, err := manager.ListKnowledgeBases(ctx)
		if err != nil {
			log.ErrorContext(ctx, "list knowledge bases failed", slog.Any("error", err))
		}
		return nil, knowledgeBases{KnowledgeBases: bases}, err
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "search",
		Description: "Search selected knowledge bases for relevant text fragments. Use list_knowledge_bases to find storage IDs. Results contain matched text, relevance scores and fragment IDs, grouped by storage.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input core.SearchRequest) (*mcp.CallToolResult, core.SearchResponse, error) {
		result, err := search.Search(ctx, input)
		if err != nil {
			log.ErrorContext(ctx, "search failed", slog.Any("error", err))
		}
		return nil, result, err
	})

	handler := mcp.NewStreamableHTTPHandler(
		func(_ *http.Request) *mcp.Server { return server },
		&mcp.StreamableHTTPOptions{
			Stateless:    true,
			JSONResponse: true,
			Logger:       log,
			OnRequestSummary: func(ctx context.Context, summary mcp.StreamableHTTPRequestSummary) {
				log.InfoContext(ctx, "mcp request", slog.String("method", summary.Method))
			},
		},
	)
	mux := http.NewServeMux()
	mux.Handle(MCPPath, http.NewCrossOriginProtection().Handler(handler))
	return mux
}
