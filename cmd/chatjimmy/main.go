package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/kichichifightclubx/chatjimmy-cli/internal/client"
	"github.com/kichichifightclubx/chatjimmy-cli/internal/commands"
	"github.com/kichichifightclubx/chatjimmy-cli/internal/config"
	"github.com/spf13/cobra"
)

var Version = "dev"

func main() {
	cfg := config.Load(Version)

	rootCmd := &cobra.Command{
		Use:   "chatjimmy",
		Short: "CLI for chatjimmy.ai (Taalas HC1 inference)",
		Long:  "Unofficial CLI for chatjimmy.ai — Llama 3.1 8B at ~17k tokens/sec. No auth required.",
		RunE: func(cmd *cobra.Command, args []string) error {
			return commands.RunInteractive(cfg)
		},
	}

	rootCmd.PersistentFlags().BoolP("version", "v", false, "Print version")

	rootCmd.PersistentFlags().StringVar(&cfg.BaseURL, "base-url", config.DefaultBaseURL, "API base URL")
	rootCmd.PersistentFlags().IntVar(&cfg.Timeout, "timeout", config.DefaultTimeout, "Request timeout (seconds)")
	rootCmd.PersistentFlags().BoolVar(&cfg.NoStream, "no-stream", false, "Buffer full response before printing")
	rootCmd.PersistentFlags().BoolVar(&cfg.Stats, "stats", false, "Print inference stats (decode_rate, ttft, etc.)")
	rootCmd.PersistentFlags().BoolVar(&cfg.NoLogo, "no-logo", false, "Skip startup logo in interactive mode")
	rootCmd.PersistentFlags().BoolVar(&cfg.JSON, "json", false, "Output machine-readable JSON")

	rootCmd.PersistentPreRunE = func(cmd *cobra.Command, args []string) error {
		// Handle --version / -v with optional --json
		if v, _ := cmd.Root().Flags().GetBool("version"); v {
			if cfg.JSON {
				out := map[string]string{"version": Version, "binary": "chatjimmy"}
				enc := json.NewEncoder(os.Stdout)
				enc.SetEscapeHTML(false)
				_ = enc.Encode(out)
			} else {
				fmt.Printf("chatjimmy version %s\n", Version)
			}
			os.Exit(0)
		}
		return nil
	}

	askCmd := &cobra.Command{
		Use:   "ask [prompt]",
		Short: "Single-turn question",
		Long:  "Send a single prompt and print the response. Use - to read from stdin. Use --file to attach a text file as context.",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			prompt := ""
			if len(args) > 0 {
				prompt = args[0]
			}
			system, _ := cmd.Flags().GetString("system")
			topK, _ := cmd.Flags().GetInt("top-k")
			filePath, _ := cmd.Flags().GetString("file")
			attachment, err := loadAttachment(filePath)
			if err != nil {
				return err
			}
			return commands.RunAskWithOptions(cfg, prompt, system, topK, attachment)
		},
	}
	askCmd.Flags().String("system", "", "System prompt")
	askCmd.Flags().Int("top-k", 8, "Top-K sampling")
	askCmd.Flags().StringP("file", "f", "", "Attach a text file as context")

	chatCmd := &cobra.Command{
		Use:   "chat",
		Short: "Multi-turn chat",
		Long:  "Read prompts from stdin, one per line; print each response.",
		RunE: func(cmd *cobra.Command, args []string) error {
			system, _ := cmd.Flags().GetString("system")
			topK, _ := cmd.Flags().GetInt("top-k")
			return commands.RunChat(cfg, system, topK)
		},
	}
	chatCmd.Flags().String("system", "", "System prompt")
	chatCmd.Flags().Int("top-k", 8, "Top-K sampling")

	streamCmd := &cobra.Command{
		Use:   "stream [prompt]",
		Short: "Stream response",
		Long:  "Stream the response token-by-token. Use --file to attach a text file as context.",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			filePath, _ := cmd.Flags().GetString("file")
			attachment, err := loadAttachment(filePath)
			if err != nil {
				return err
			}
			return commands.RunStream(cfg, args[0], attachment)
		},
	}
	streamCmd.Flags().StringP("file", "f", "", "Attach a text file as context")

	healthCmd := &cobra.Command{
		Use:   "health",
		Short: "Check API health",
		RunE: func(cmd *cobra.Command, args []string) error {
			return commands.RunHealth(cfg)
		},
	}

	modelsCmd := &cobra.Command{
		Use:   "models",
		Short: "List available models",
		RunE: func(cmd *cobra.Command, args []string) error {
			return commands.RunModels(cfg)
		},
	}

	rootCmd.AddCommand(askCmd, chatCmd, streamCmd, healthCmd, modelsCmd)

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// loadAttachment reads a file and returns an Attachment, or nil if path is empty.
func loadAttachment(path string) (*client.Attachment, error) {
	if path == "" {
		return nil, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read file %s: %w", path, err)
	}
	return &client.Attachment{
		Name:    filepath.Base(path),
		Size:    len(data),
		Content: string(data),
	}, nil
}
