package obsidian

import (
	"slices"
	"testing"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

func TestTheObsidianPluginDeclaresItsEnvPrefix(t *testing.T) {
	if !slices.Contains(contracts.Default.EnvPrefixes(), "OBSIDIAN_") {
		t.Fatalf("env prefixes = %v, want OBSIDIAN_ so its settings stay plain", contracts.Default.EnvPrefixes())
	}
}
