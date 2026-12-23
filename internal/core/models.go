package core

// KnowledgeBase identifies a storage associated with a project in rag-manager.
type KnowledgeBase struct {
	StorageID   int64  `json:"storage_id"`
	ProjectID   int64  `json:"project_id"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
}

type SearchRequest struct {
	Query      string  `json:"query"           jsonschema:"Natural language question or search query"`
	StorageIDs []int64 `json:"storage_ids"     jsonschema:"One or more storage_id values from list_knowledge_bases (maximum 20)"`
	Limit      *int    `json:"limit,omitempty" jsonschema:"Maximum matches per knowledge base (1 to 100, default 10)"`
}

type SearchResponse struct {
	Results []StorageResult `json:"results"`
}

type StorageResult struct {
	StorageID int64   `json:"storage_id"`
	Matches   []Match `json:"matches"`
}

type Match struct {
	PointID string  `json:"point_id"`
	Score   float64 `json:"score"`
	Text    string  `json:"text"`
}
