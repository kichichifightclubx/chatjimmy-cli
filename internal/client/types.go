package client

// Message represents a chat message.
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// ChatOptions holds chat parameters.
type ChatOptions struct {
	SelectedModel string `json:"selectedModel"`
	SystemPrompt string `json:"systemPrompt"`
	TopK         int    `json:"topK"`
}

// ChatRequest is the POST /api/chat body.
type ChatRequest struct {
	Messages   []Message   `json:"messages"`
	ChatOptions ChatOptions `json:"chatOptions"`
	Attachment  *Attachment `json:"attachment"`
}

// Attachment for file context.
type Attachment struct {
	Name    string `json:"name"`
	Size    int    `json:"size"`
	Content string `json:"content"`
}

// Stats from the streaming response.
type Stats struct {
	PrefillTokens  int     `json:"prefill_tokens"`
	PrefillRate    float64 `json:"prefill_rate"`
	DecodeTokens   int     `json:"decode_tokens"`
	DecodeRate     float64 `json:"decode_rate"`
	TotalTokens    int     `json:"total_tokens"`
	TTFT           float64 `json:"ttft"`
	TotalTime      float64 `json:"total_time"`
	RoundtripTime  float64 `json:"roundtrip_time"`
	DoneReason     string  `json:"done_reason"`
	TotalDuration  float64 `json:"total_duration"`
}

// ChatResponse holds text and optional stats.
type ChatResponse struct {
	Text  string
	Stats *Stats
}

// HealthStatus from GET /api/health.
type HealthStatus struct {
	Status         string `json:"status"`
	Nextjs         string `json:"nextjs"`
	Backend        string `json:"backend"`
	BackendStatus  int    `json:"backendStatus"`
	BackendDetails map[string]interface{} `json:"backendDetails"`
	Timestamp      string `json:"timestamp"`
}

// Healthy returns true when status and backend are ok.
func (h *HealthStatus) Healthy() bool {
	return h.Status == "ok" && h.Backend == "healthy"
}

// Model from GET /api/models.
type Model struct {
	ID      string `json:"id"`
	Object  string `json:"object"`
	Created int64  `json:"created"`
	OwnedBy string `json:"owned_by"`
}

// ModelsResponse from GET /api/models.
type ModelsResponse struct {
	Object string  `json:"object"`
	Data   []Model `json:"data"`
}
