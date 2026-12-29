package obsidian

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	contracts "github.com/Herrscherd/herrscher-contracts"
	"github.com/Herrscherd/herrscher-contracts/plugin"
)

func findPlugin(t *testing.T) plugin.Plugin {
	t.Helper()
	plugins := plugin.Default.Memories()
	for index := range plugins {
		if plugins[index].Manifest.Kind == "obsidian" {
			return plugins[index]
		}
	}
	t.Fatal("obsidian memory plugin not registered")
	return plugin.Plugin{}
}

func TestManifestVaultIsOptional(t *testing.T) {
	p := findPlugin(t)
	for _, s := range p.Manifest.Config {
		if s.Key == "vault" && s.Required {
			t.Fatal("vault setting must be optional (Required=false)")
		}
	}
	if _, err := plugin.Resolve(p.Manifest.Config, func(string) string { return "" }); err != nil {
		t.Fatalf("Resolve with empty env: %v", err)
	}
}

func TestFactoryUsesExplicitVaultAndInitsObsidian(t *testing.T) {
	root := filepath.Join(t.TempDir(), "vault")
	p := findPlugin(t)
	mem, err := p.Memory(context.Background(), contracts.PluginConfig{Settings: map[string]string{"vault": root}})
	if err != nil {
		t.Fatalf("factory: %v", err)
	}
	closeOnCleanup(t, mem)
	if _, err := os.Stat(filepath.Join(root, ".obsidian", "app.json")); err != nil {
		t.Fatalf("factory did not init .obsidian: %v", err)
	}
}

func TestSelfRegisteredAsMemory(t *testing.T) {
	found := false
	for _, p := range plugin.Default.Memories() {
		if p.Manifest.Kind == "obsidian" {
			found = true
			if p.Memory == nil {
				t.Fatalf("obsidian plugin registered without a Memory factory")
			}
		}
	}
	if !found {
		t.Fatalf("obsidian plugin did not self-register as a memory plugin")
	}
}

func TestFactoryBuildsMemory(t *testing.T) {
	cfg := contracts.PluginConfig{Settings: map[string]string{"vault": t.TempDir()}}
	var factory plugin.MemoryFactory
	for _, p := range plugin.Default.Memories() {
		if p.Manifest.Kind == "obsidian" {
			factory = p.Memory
		}
	}
	mem, err := factory(context.Background(), cfg)
	if err != nil {
		t.Fatalf("factory: %v", err)
	}
	if err := mem.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
}
