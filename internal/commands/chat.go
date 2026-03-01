package commands

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/kichichifightclubx/chatjimmy-cli/internal/client"
	"github.com/kichichifightclubx/chatjimmy-cli/internal/config"
)

// RunChat runs multi-turn chat: reads from stdin or prompts interactively.
func RunChat(cfg *config.Config, systemPrompt string, topK int) error {
	if topK <= 0 {
		topK = 8
	}

	cl := client.New(cfg.BaseURL, cfg.Timeout)
	messages := []client.Message{}

	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		messages = append(messages, client.Message{Role: "user", Content: line})
		resp, err := cl.Chat(messages, systemPrompt, topK, nil)
		if err != nil {
			return err
		}
		fmt.Println(resp.Text)
		if cfg.Stats && resp.Stats != nil {
			printStats(resp.Stats)
		}
		messages = append(messages, client.Message{Role: "assistant", Content: resp.Text})
	}
	return scanner.Err()
}
