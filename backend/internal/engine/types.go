package engine

type Document struct {
    ID       string            `json:"id"`
    Title    string            `json:"title"`
    Content  string            `json:"content"`
    Category string            `json:"category"`
    Vector   []float32         `json:"vector,omitempty"`
    Metadata map[string]string `json:"metadata,omitempty"`
}

type QueryResult struct {
    DocID string  `json:"doc_id"`
    Score float32 `json:"score"`
}
