package commands

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/kichichifightclubx/chatjimmy-cli/internal/client"
	"github.com/kichichifightclubx/chatjimmy-cli/internal/config"
	"github.com/kichichifightclubx/chatjimmy-cli/pkg/ui"
)

// RunInteractive starts the REPL.
func RunInteractive(cfg *config.Config) error {
	if !cfg.NoLogo && !cfg.JSON {
		fmt.Fprint(os.Stderr, ui.Logo())
		if cfg.Version != "" {
			fmt.Fprintf(os.Stderr, "chatjimmy %s\n\n", cfg.Version)
		}
		fmt.Fprint(os.Stderr, ui.CommandMenu())
	}

	cl := client.New(cfg.BaseURL, cfg.Timeout)
	messages := []client.Message{}
	scanner := bufio.NewScanner(os.Stdin)

	for {
		if !scanner.Scan() {
			break
		}
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			fmt.Fprint(os.Stderr, "chatjimmy> ")
			continue
		}

		// Built-in commands
		switch strings.ToLower(line) {
		case "exit", "quit":
			return nil
		case "clear", "/clear":
			messages = nil
			fmt.Fprintln(os.Stderr, "Conversation cleared.")
			fmt.Fprint(os.Stderr, "chatjimmy> ")
			continue
		case "health":
			if err := RunHealth(cfg); err != nil {
				fmt.Fprintf(os.Stderr, "health: %v\n", err)
			}
			fmt.Fprint(os.Stderr, "chatjimmy> ")
			continue
		case "models":
			if err := RunModels(cfg); err != nil {
				fmt.Fprintf(os.Stderr, "models: %v\n", err)
			}
			fmt.Fprint(os.Stderr, "chatjimmy> ")
			continue
		}

		// Check for ask/stream/chat prefix
		if strings.HasPrefix(line, "ask ") {
			prompt := strings.TrimSpace(line[4:])
			if err := RunAsk(cfg, prompt); err != nil {
				fmt.Fprintf(os.Stderr, "error: %v\n", err)
			}
			fmt.Fprint(os.Stderr, "\nchatjimmy> ")
			continue
		}
		if strings.HasPrefix(line, "stream ") {
			prompt := strings.TrimSpace(line[7:])
			if err := RunStream(cfg, prompt, nil); err != nil {
				fmt.Fprintf(os.Stderr, "error: %v\n", err)
			}
			fmt.Fprint(os.Stderr, "\nchatjimmy> ")
			continue
		}

		// Default: treat as user message, send to API
		messages = append(messages, client.Message{Role: "user", Content: line})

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
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			messages = messages[:len(messages)-1]
			fmt.Fprint(os.Stderr, "chatjimmy> ")
			continue
		}
		if resp.Text != "" && cfg.NoStream {
			fmt.Println(resp.Text)
		}
		if cfg.Stats && resp.Stats != nil {
			printStats(resp.Stats)
		}
		messages = append(messages, client.Message{Role: "assistant", Content: resp.Text})
		fmt.Fprint(os.Stderr, "chatjimmy> ")
	}
	return scanner.Err()
}
