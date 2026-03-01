package client

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
)

const (
	defaultModel = "llama3.1-8B"
	userAgent    = "chatjimmy-cli/1.0"
	statsMarker  = "<|stats|>"
)

var statsRe = regexp.MustCompile(`<\|stats\|>([\s\S]+?)<\|/stats\|>`)

// Client for the chatjimmy.ai API.
type Client struct {
	BaseURL string
	Timeout int
	HTTP    *http.Client
}

// New creates a new Client.
func New(baseURL string, timeoutSec int) *Client {
	if baseURL == "" {
		baseURL = "https://chatjimmy.ai"
	}
	baseURL = strings.TrimSuffix(baseURL, "/")
	if timeoutSec <= 0 {
		timeoutSec = 30
	}
	return &Client{
		BaseURL: baseURL,
		Timeout: timeoutSec,
		HTTP: &http.Client{
			Timeout: time.Duration(timeoutSec) * time.Second,
		},
	}
}

// Chat sends a chat request and returns the full response (buffered).
func (c *Client) Chat(messages []Message, systemPrompt string, topK int, attachment *Attachment) (*ChatResponse, error) {
	req, _ := http.NewRequest(http.MethodPost, c.BaseURL+"/api/chat", c.buildRequest(messages, systemPrompt, topK, attachment))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", userAgent)
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error %d: %s", resp.StatusCode, string(body))
	}
	return c.parseStreamedResponse(resp.Body, nil)
}

// ChatStream sends a chat request and streams the response, calling onChunk for each text chunk.
func (c *Client) ChatStream(messages []Message, systemPrompt string, topK int, attachment *Attachment, onChunk func(string)) (*ChatResponse, error) {
	req, _ := http.NewRequest(http.MethodPost, c.BaseURL+"/api/chat", c.buildRequest(messages, systemPrompt, topK, attachment))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", userAgent)
	httpClient := *c.HTTP
	httpClient.Timeout = 0 // no timeout for streaming
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error %d: %s", resp.StatusCode, string(body))
	}
	if onChunk != nil {
		return c.readStreamWithCallback(resp.Body, onChunk)
	}
	return c.parseStreamedResponse(resp.Body, nil)
}

func (c *Client) buildRequest(messages []Message, systemPrompt string, topK int, attachment *Attachment) io.Reader {
	if topK <= 0 {
		topK = 8
	}
	body := ChatRequest{
		Messages: messages,
		ChatOptions: ChatOptions{
			SelectedModel: defaultModel,
			SystemPrompt:  systemPrompt,
			TopK:          topK,
		},
		Attachment: attachment,
	}
	b, _ := json.Marshal(body)
	return strings.NewReader(string(b))
}

// readStreamWithCallback reads the full response, parses text and stats, and calls onChunk with the text.
func (c *Client) readStreamWithCallback(r io.Reader, onChunk func(string)) (*ChatResponse, error) {
	return c.parseStreamedResponse(r, onChunk)
}

// parseStreamedResponse reads the response body. API returns plain text stream;
// stats may appear at end as <|stats|>{...}<|/stats|>.
func (c *Client) parseStreamedResponse(r io.Reader, onChunk func(string)) (*ChatResponse, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("read error: %w", err)
	}
	full := string(data)
	var stats *Stats
	if m := statsRe.FindStringSubmatch(full); len(m) > 1 {
		idx := strings.Index(full, statsMarker)
		text := strings.TrimSpace(full[:idx])
		if onChunk != nil {
			onChunk(text)
		}
		_ = json.Unmarshal([]byte(m[1]), &stats)
		return &ChatResponse{Text: text, Stats: stats}, nil
	}
	if onChunk != nil {
		onChunk(strings.TrimSpace(full))
	}
	return &ChatResponse{Text: strings.TrimSpace(full), Stats: nil}, nil
}

// Health checks the API health.
func (c *Client) Health() (*HealthStatus, error) {
	req, _ := http.NewRequest(http.MethodGet, c.BaseURL+"/api/health", nil)
	req.Header.Set("User-Agent", userAgent)
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, fmt.Errorf("health check failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("health API error %d: %s", resp.StatusCode, string(body))
	}
	var h HealthStatus
	if err := json.NewDecoder(resp.Body).Decode(&h); err != nil {
		return nil, fmt.Errorf("decode health: %w", err)
	}
	return &h, nil
}

// Models returns available models.
func (c *Client) Models() ([]Model, error) {
	mr, err := c.ModelsRaw()
	if err != nil {
		return nil, err
	}
	return mr.Data, nil
}

// ModelsRaw returns the raw API response for models (for --json output).
func (c *Client) ModelsRaw() (*ModelsResponse, error) {
	req, _ := http.NewRequest(http.MethodGet, c.BaseURL+"/api/models", nil)
	req.Header.Set("User-Agent", userAgent)
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, fmt.Errorf("models request failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("models API error %d: %s", resp.StatusCode, string(body))
	}
	var mr ModelsResponse
	if err := json.NewDecoder(resp.Body).Decode(&mr); err != nil {
		return nil, fmt.Errorf("decode models: %w", err)
	}
	return &mr, nil
}
