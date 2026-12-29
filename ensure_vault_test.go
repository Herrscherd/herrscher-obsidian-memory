package obsidian

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/Herrscherd/herrscher-contracts/memory"
)

func TestEnsureVaultCreatesObsidianConfig(t *testing.T) {
	root := filepath.Join(t.TempDir(), "vault")
	m, err := EnsureVault(root)
	if err != nil {
		t.Fatalf("EnsureVault: %v", err)
	}
	closeOnCleanup(t, m)

	for _, name := range []string{".obsidian/app.json", ".obsidian/appearance.json"} {
		if _, err = os.Stat(filepath.Join(root, name)); err != nil {
			t.Fatalf("expected %s to exist: %v", name, err)
		}
	}

	if err = m.Record(context.Background(), memory.Node{Key: "n", Kind: memory.KindDecision, Title: "t"}); err != nil {
		t.Fatalf("Record: %v", err)
	}
	sg, err := m.Recall(context.Background(), "n", 0)
	if err != nil || sg.Root.Key != "n" {
		t.Fatalf("Recall: %+v err=%v", sg, err)
	}
}

func TestEnsureVaultNeverOverwritesExistingObsidianConfig(t *testing.T) {
	root := filepath.Join(t.TempDir(), "vault")
	if err := os.MkdirAll(filepath.Join(root, ".obsidian"), 0o755); err != nil {
		t.Fatal(err)
	}
	custom := []byte(`{"theme":"obsidian"}`)
	if err := os.WriteFile(filepath.Join(root, ".obsidian", "app.json"), custom, 0o644); err != nil {
		t.Fatal(err)
	}

	m, err := EnsureVault(root)
	if err != nil {
		t.Fatalf("EnsureVault: %v", err)
	}
	closeOnCleanup(t, m)

	got, err := os.ReadFile(filepath.Join(root, ".obsidian", "app.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, custom) {
		t.Fatalf("app.json overwritten: got %q, want %q", got, custom)
	}
}

func TestEnsureAgentAndProjectAreIdempotent(t *testing.T) {
	root := filepath.Join(t.TempDir(), "vault")
	m, err := EnsureVault(root)
	if err != nil {
		t.Fatalf("EnsureVault: %v", err)
	}
	closeOnCleanup(t, m)
	ctx := context.Background()

	var p memory.Provisioner = m

	if err = p.EnsureProject(ctx, memory.ProjectKey("game"), "game"); err != nil {
		t.Fatalf("EnsureProject: %v", err)
	}
	if err = p.EnsureAgent(ctx, memory.AgentKey("scripter"), "scripter"); err != nil {
		t.Fatalf("EnsureAgent: %v", err)
	}

	proj, err := loadNote(t, m, memory.ProjectKey("game"))
	if err != nil {
		t.Fatalf("load project: %v", err)
	}
	proj.Body = "hand-edited"
	if err = m.Record(ctx, proj); err != nil {
		t.Fatalf("Record: %v", err)
	}
	if err = p.EnsureProject(ctx, memory.ProjectKey("game"), "game"); err != nil {
		t.Fatalf("EnsureProject (2nd): %v", err)
	}
	got, err := loadNote(t, m, memory.ProjectKey("game"))
	if err != nil {
		t.Fatalf("reload project: %v", err)
	}
	if got.Body != "hand-edited" {
		t.Fatalf("EnsureProject clobbered an existing node: body=%q", got.Body)
	}
	if got.Kind != memory.KindProject {
		t.Fatalf("project kind: got %q, want %q", got.Kind, memory.KindProject)
	}

	s := memory.Scope{Project: memory.ProjectKey("game"), Agent: memory.AgentKey("scripter")}
	if err := memory.RecordShared(ctx, m, s, memory.Node{Key: "facts/eco", Kind: memory.KindDecision, Title: "eco"}); err != nil {
		t.Fatalf("RecordShared: %v", err)
	}
	if err := memory.RecordPrivate(ctx, m, s, memory.Node{Key: "skills/ds", Kind: memory.KindDecision, Title: "ds"}); err != nil {
		t.Fatalf("RecordPrivate: %v", err)
	}
	if _, err := memory.RecallScoped(ctx, m, s, 1); err != nil {
		t.Fatalf("RecallScoped: %v", err)
	}
}
