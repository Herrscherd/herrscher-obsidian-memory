package obsidian

import (
	"context"
	"errors"
	"fmt"

	"github.com/Herrscherd/herrscher-contracts/memory"
)

// EnsureVault opens (creating if absent) the vault at root and additionally
// writes a minimal .obsidian/ app config when it is missing, so the Obsidian app
// opens the folder as a vault without prompting. It is the create-or-open
// superset of New: New stays open-only/strict (no .obsidian/ writes); EnsureVault
// is what the manifest/host use. Existing .obsidian/ files are never overwritten.
func EnsureVault(root string) (*Memory, error) {
	vault, err := New(root)
	if err != nil {
		return nil, err
	}
	if err := vault.ensureObsidianDir(); err != nil {
		return nil, errors.Join(err, vault.Close())
	}
	return vault, nil
}

func (m *Memory) ensureObsidianDir() error {
	if err := m.root.MkdirAll(".obsidian", privateDirMode); err != nil {
		return fmt.Errorf("obsidian: create .obsidian dir: %w", err)
	}
	for _, name := range []string{".obsidian/app.json", ".obsidian/appearance.json"} {
		if _, err := m.root.Stat(name); err == nil {
			continue
		}
		if err := m.root.WriteFile(name, []byte("{}\n"), privateFileMode); err != nil {
			return fmt.Errorf("obsidian: write %s: %w", name, err)
		}
	}
	return nil
}

// EnsureAgent ensures the private KindAgent root node at key exists, creating it
// with title as its heading only when absent (idempotent, it never overwrites an
// existing node). Callers pass memory.AgentKey(name) so the node lands exactly
// where the orchestrator's scope will look.
func (m *Memory) EnsureAgent(ctx context.Context, key, title string) error {
	return m.ensure(ctx, memory.Node{Key: key, Kind: memory.KindAgent, Title: title})
}

// EnsureProject ensures the shared KindProject root node at key exists, creating
// it only when absent (idempotent). Callers pass memory.ProjectKey(name).
func (m *Memory) EnsureProject(ctx context.Context, key, title string) error {
	return m.ensure(ctx, memory.Node{Key: key, Kind: memory.KindProject, Title: title})
}

var _ memory.Provisioner = (*Memory)(nil)
