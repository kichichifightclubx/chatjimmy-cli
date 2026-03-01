package commands

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/kichichifightclubx/chatjimmy-cli/internal/client"
	"github.com/kichichifightclubx/chatjimmy-cli/internal/config"
)

// askJSONOutput is the JSON structure for ask --json.
type askJSONOutput struct {
	Content string        `json:"content"`
	Stats   *client.Stats `json:"stats,omitempty"`
}

// RunAsk executes the ask command: single-turn question.
func RunAsk(cfg *config.Config, prompt string) error {
	if prompt == "" || prompt == "-" {
		// Read from stdin
		data, err := io.ReadAll(os.Stdin)
		if err != nil {
			return fmt.Errorf("read stdin: %w", err)
		}
		prompt = strings.TrimSpace(string(data))
	}
	if prompt == "" {
		return fmt.Errorf("prompt is required (use - to read from stdin)")
	}

	cl := client.New(cfg.BaseURL, cfg.Timeout)
	messages := []client.Message{{Role: "user", Content: prompt}}

	var resp *client.ChatResponse
	var err error
	if cfg.NoStream {
		resp, err = cl.Chat(messages, "", 8, nil)
	} else {
		resp, err = cl.ChatStream(messages, "", 8, nil, func(s string) {
			fmt.Print(s)
		})
	}
	if err != nil {
		return err
	}
	if resp.Text != "" && cfg.NoStream {
		fmt.Println(resp.Text)
	}
	if cfg.Stats && resp.Stats != nil {
		printStats(resp.Stats)
	}
	return nil
}

// RunAskWithOptions runs ask with system prompt, top-k, and optional file attachment.
func RunAskWithOptions(cfg *config.Config, prompt, systemPrompt string, topK int, attachment *client.Attachment) error {
	if prompt == "" || prompt == "-" {
		data, err := io.ReadAll(os.Stdin)
		if err != nil {
			return fmt.Errorf("read stdin: %w", err)
		}
		prompt = strings.TrimSpace(string(data))
	}
	if prompt == "" {
		return fmt.Errorf("prompt is required")
	}
	if topK <= 0 {
		topK = 8
	}

	cl := client.New(cfg.BaseURL, cfg.Timeout)
	messages := []client.Message{{Role: "user", Content: prompt}}

	var resp *client.ChatResponse
	var err error
	if cfg.JSON {
		// With --json, don't stream tokens to stdout; buffer and output as JSON
		resp, err = cl.Chat(messages, systemPrompt, topK, attachment)
	} else if cfg.NoStream {
		resp, err = cl.Chat(messages, systemPrompt, topK, attachment)
	} else {
		resp, err = cl.ChatStream(messages, systemPrompt, topK, attachment, func(s string) {
			fmt.Print(s)
		})
	}
	if err != nil {
		return err
	}
	if cfg.JSON {
		out := askJSONOutput{Content: resp.Text, Stats: resp.Stats}
		enc := json.NewEncoder(os.Stdout)
		enc.SetEscapeHTML(false)
		return enc.Encode(out)
	}
	if resp.Text != "" && cfg.NoStream {
		fmt.Println(resp.Text)
	}
	if cfg.Stats && resp.Stats != nil {
		printStats(resp.Stats)
	}
	return nil
}

func printStats(s *client.Stats) {
	fmt.Fprintf(os.Stderr, "\n--- stats ---\n")
	fmt.Fprintf(os.Stderr, "decode_tokens: %d, decode_rate: %.0f tok/s\n", s.DecodeTokens, s.DecodeRate)
	fmt.Fprintf(os.Stderr, "ttft: %.3fs, total_time: %.3fs\n", s.TTFT, s.TotalTime)
}
