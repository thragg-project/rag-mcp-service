package clients

import (
	"context"
	"net/http"

	"github.com/thragg-project/rag-mcp-service/internal/core"
)

type Manager struct{ endpoint }

func NewManager(baseURL string, client *http.Client) *Manager {
	return &Manager{newEndpoint("rag-manager", baseURL, client)}
}

func (m *Manager) ListKnowledgeBases(ctx context.Context) ([]core.KnowledgeBase, error) {
	var projects []struct {
		ID          int64  `json:"id"`
		Name        string `json:"name"`
		Description string `json:"description"`
		Storage     struct {
			ID          int64  `json:"id"`
			Description string `json:"description"`
		} `json:"storage"`
	}
	if err := m.request(ctx, http.MethodGet, "/api/v1/projects", nil, &projects); err != nil {
		return nil, err
	}

	bases := make([]core.KnowledgeBase, 0, len(projects))
	for _, project := range projects {
		if project.Storage.ID <= 0 {
			continue
		}
		description := project.Storage.Description
		if description == "" {
			description = project.Description
		}
		bases = append(bases, core.KnowledgeBase{
			StorageID:   project.Storage.ID,
			ProjectID:   project.ID,
			Name:        project.Name,
			Description: description,
		})
	}
	return bases, nil
}

func (m *Manager) Check(ctx context.Context) error {
	return m.request(ctx, http.MethodGet, "/api/v1/projects", nil, nil)
}
