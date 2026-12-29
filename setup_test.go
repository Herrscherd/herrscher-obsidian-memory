package obsidian

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Herrscherd/herrscher-contracts/i18n/i18ntest"
	"github.com/Herrscherd/herrscher-contracts/plugin"
)

func TestTheRegisteredSetupIsValid(t *testing.T) {
	plugins := plugin.Default.Plugins()
	found := false
	for index := range plugins {
		if plugins[index].Manifest.Kind != "obsidian" {
			continue
		}
		found = plugins[index].Setup != nil
		if err := plugin.ValidateSetup(&plugins[index]); err != nil {
			t.Fatalf("ValidateSetup = %v, want nil", err)
		}
	}
	if !found {
		t.Fatal("the plugin registers no setup")
	}
	i18ntest.Check(t, setupCatalog{})
}

func TestSetupChecksTheVaultFolder(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "note.md")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	cases := map[string]struct {
		vault   string
		message string
		state   plugin.SetupState
	}{
		"none":             {"", "obsidian.setup.empty", plugin.SetupFailed},
		"writable":         {dir, "obsidian.setup.ok", plugin.SetupPassed},
		"to create":        {filepath.Join(dir, "new"), "obsidian.setup.create", plugin.SetupPassed},
		"without a parent": {filepath.Join(dir, "a", "b"), "obsidian.setup.bad", plugin.SetupFailed},
		"a file":           {file, "obsidian.setup.bad", plugin.SetupFailed},
		"relative":         {".", "obsidian.setup.bad", plugin.SetupFailed},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			got := checkSetupVault(t.Context(), plugin.SetupProbe{Values: map[string]string{vaultSetting: tc.vault}})
			if got.State != tc.state || got.Message.Key != tc.message {
				t.Fatalf("check = %+v, want state %d, message %q", got, tc.state, tc.message)
			}
		})
	}
	leftovers, err := filepath.Glob(filepath.Join(dir, ".herrscher-setup-*"))
	if err != nil || len(leftovers) != 0 {
		t.Fatalf("the write test left %v (%v)", leftovers, err)
	}
}
