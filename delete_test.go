package obsidian

import (
	"context"
	"testing"

	"github.com/Herrscherd/herrscher-contracts/memory"
)

func TestDeleteRemovesNode(t *testing.T) {
	m := mustNew(t, t.TempDir())
	closeOnCleanup(t, m)
	ctx := context.Background()
	if err := m.Record(ctx, memory.Node{Key: "a/b", Kind: memory.KindDecision}); err != nil {
		t.Fatal(err)
	}
	if err := m.Delete(ctx, "a/b"); err != nil {
		t.Fatal(err)
	}
	if _, err := m.Locate(ctx, "a/b"); err == nil {
		t.Fatal("node should be gone after Delete")
	}
}

func TestDeleteIdempotent(t *testing.T) {
	m := mustNew(t, t.TempDir())
	closeOnCleanup(t, m)
	if err := m.Delete(context.Background(), "never/existed"); err != nil {
		t.Fatalf("Delete of absent key must be nil, got %v", err)
	}
}
