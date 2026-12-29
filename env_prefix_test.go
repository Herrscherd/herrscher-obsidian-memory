package obsidian

import (
	"slices"
	"testing"

	"github.com/Herrscherd/herrscher-contracts/plugin"
)

func TestTheObsidianPluginDeclaresItsEnvPrefix(t *testing.T) {
	if !slices.Contains(plugin.Default.EnvPrefixes(), "OBSIDIAN_") {
		t.Fatalf("env prefixes = %v, want OBSIDIAN_ so its settings stay plain", plugin.Default.EnvPrefixes())
	}
}
