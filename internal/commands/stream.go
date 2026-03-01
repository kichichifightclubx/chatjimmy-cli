package commands

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/kichichifightclubx/chatjimmy-cli/internal/client"
	"github.com/kichichifightclubx/chatjimmy-cli/internal/config"
)

// RunStream executes the stream command: stream response token-by-token.
func RunStream(cfg *config.Config, prompt string, attachment *client.Attachment) error {
	if prompt == "" {
		return fmt.Errorf("prompt is required")
	}

	cl := client.New(cfg.BaseURL, cfg.Timeout)
	messages := []client.Message{{Role: "user", Content: prompt}}

	var resp *client.ChatResponse
	var err error
	if cfg.JSON {
		// With --json, buffer and output as single JSON object (same as ask)
		resp, err = cl.Chat(messages, "", 8, attachment)
	} else {
		resp, err = cl.ChatStream(messages, "", 8, attachment, func(s string) {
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
	if cfg.Stats && resp.Stats != nil {
		printStats(resp.Stats)
	}
	return nil
}
