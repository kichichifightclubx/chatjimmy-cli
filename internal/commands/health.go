package commands

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/kichichifightclubx/chatjimmy-cli/internal/client"
	"github.com/kichichifightclubx/chatjimmy-cli/internal/config"
)

// RunHealth checks the API health.
func RunHealth(cfg *config.Config) error {
	cl := client.New(cfg.BaseURL, cfg.Timeout)
	h, err := cl.Health()
	if err != nil {
		return err
	}
	if cfg.JSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetEscapeHTML(false)
		return enc.Encode(h)
	}
	if h.Healthy() {
		fmt.Printf("status: ok\nbackend: %s\ntimestamp: %s\n", h.Backend, h.Timestamp)
		return nil
	}
	fmt.Printf("status: %s\nbackend: %s\n", h.Status, h.Backend)
	return nil
}
