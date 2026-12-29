package obsidian

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	contracts "github.com/Herrscherd/herrscher-contracts"
	"github.com/Herrscherd/herrscher-contracts/memory"
	"github.com/Herrscherd/herrscher-contracts/plugin"
)

func init() {
	plugin.Register(plugin.Plugin{
		Manifest: contracts.Manifest{
			Kind:     "obsidian",
			Category: contracts.CategoryMemory,
			Status:   contracts.StatusLive,
			Config: []contracts.Setting{
				{Key: vaultSetting, Env: vaultVariable, Help: "path to the memory vault directory (default ~/.herrscher/memory)", Required: false},
				{Key: "node-budget", Env: "OBSIDIAN_NODE_BUDGET", Help: "per-node Body budget in runes; 0 disables (default 2000)", Required: false},
			},
			EnvPrefixes: []string{"OBSIDIAN_"},
		},
		Catalog: setupCatalog{},
		Setup:   setupDeclaration(),
		Memory: func(_ context.Context, cfg contracts.PluginConfig) (memory.Memory, error) {
			root := cfg.Get(vaultSetting)
			if root == "" {
				home, err := os.UserHomeDir()
				if err != nil {
					return nil, fmt.Errorf("obsidian: default vault path: %w", err)
				}
				root = filepath.Join(home, ".herrscher", "memory")
			}
			mem, err := EnsureVault(root)
			if err != nil {
				return nil, err
			}
			budget := 2000
			if v := cfg.Get("node-budget"); v != "" {
				parsed, err := strconv.Atoi(v)
				if err != nil {
					return nil, fmt.Errorf("obsidian: node-budget: %w", err)
				}
				budget = parsed
			}
			mem.SetNodeBudget(budget)
			return mem, nil
		},
	})
}
