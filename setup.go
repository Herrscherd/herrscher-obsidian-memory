package obsidian

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/Herrscherd/herrscher-contracts/plugin"
)

const (
	vaultSetting   = "vault"
	vaultVariable  = "OBSIDIAN_VAULT"
	setupKeyPrefix = "obsidian.setup."
)

var (
	errVaultNotDirectory = errors.New("not a directory")
	errVaultRelative     = errors.New("not an absolute path")
)

//go:embed setup
var setupFiles embed.FS

type setupCatalog struct{}

func (setupCatalog) Open(name string) (fs.File, error) {
	if !fs.ValidPath(name) {
		return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrInvalid}
	}
	file, err := setupFiles.Open(path.Join("setup", name))
	if err != nil {
		return nil, fmt.Errorf("setup catalog: %w", err)
	}
	return file, nil
}

func setupDeclaration() *plugin.SetupDeclaration {
	return &plugin.SetupDeclaration{
		Module:      "github.com/Herrscherd/herrscher-obsidian-memory",
		About:       setupKeyPrefix + "about",
		Recommended: true,
		Screen: &plugin.SetupScreen{
			Modes: []plugin.SetupMode{{
				Fields: []plugin.SetupField{{
					Key:         vaultSetting,
					Env:         vaultVariable,
					Label:       setupKeyPrefix + "vault",
					Hint:        setupKeyPrefix + "vault_hint",
					Placeholder: "~/.herrscher/memory",
					Path:        true,
					Summary:     true,
				}},
				Action: setupKeyPrefix + "probe",
				Check:  plugin.SetupCheck{Reads: []string{vaultSetting}, Run: checkSetupVault},
			}},
		},
	}
}

func checkSetupVault(_ context.Context, probe plugin.SetupProbe) plugin.SetupResult {
	vault := strings.TrimSpace(probe.Values[vaultSetting])
	if vault == "" {
		return plugin.SetupResult{Message: plugin.SetupMessage{Key: setupKeyPrefix + "empty"}}
	}
	if !filepath.IsAbs(vault) {
		return unusableVault(errVaultRelative)
	}
	info, err := os.Stat(vault)
	if errors.Is(err, os.ErrNotExist) {
		if parent, parentErr := os.Stat(filepath.Dir(vault)); parentErr == nil && parent.IsDir() {
			return plugin.SetupResult{State: plugin.SetupPassed, Message: plugin.SetupMessage{Key: setupKeyPrefix + "create"}}
		}
	}
	if err != nil {
		return unusableVault(err)
	}
	if !info.IsDir() {
		return unusableVault(errVaultNotDirectory)
	}
	if err := writeSetupFile(vault); err != nil {
		return unusableVault(err)
	}
	return plugin.SetupResult{State: plugin.SetupPassed, Message: plugin.SetupMessage{Key: setupKeyPrefix + "ok"}}
}

func writeSetupFile(vault string) error {
	probe, err := os.CreateTemp(vault, ".herrscher-setup-*")
	if err != nil {
		return err
	}
	return errors.Join(probe.Close(), os.Remove(probe.Name()))
}

func unusableVault(err error) plugin.SetupResult {
	return plugin.SetupResult{Message: plugin.SetupMessage{Key: setupKeyPrefix + "bad", Params: map[string]any{"Err": err.Error()}}}
}
