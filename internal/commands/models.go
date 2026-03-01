package commands

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/kichichifightclubx/chatjimmy-cli/internal/client"
	"github.com/kichichifightclubx/chatjimmy-cli/internal/config"
)

// RunModels lists available models.
func RunModels(cfg *config.Config) error {
	cl := client.New(cfg.BaseURL, cfg.Timeout)
	if cfg.JSON {
		mr, err := cl.ModelsRaw()
		if err != nil {
			return err
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetEscapeHTML(false)
		return enc.Encode(mr)
	}
	models, err := cl.Models()
	if err != nil {
		return err
	}
	for _, m := range models {
		fmt.Printf("%s (by %s)\n", m.ID, m.OwnedBy)
	}
	return nil
}
