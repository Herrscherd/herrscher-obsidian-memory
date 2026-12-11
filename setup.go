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

	contracts "github.com/Herrscherd/herrscher-contracts"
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

func setupDeclaration() *contracts.SetupDeclaration {
	return &contracts.SetupDeclaration{
		Module:      "github.com/Herrscherd/herrscher-obsidian-memory",
		About:       setupKeyPrefix + "about",
		Recommended: true,
		Screen: &contracts.SetupScreen{
			Modes: []contracts.SetupMode{{
				Fields: []contracts.SetupField{{
					Key:         vaultSetting,
					Env:         vaultVariable,
					Label:       setupKeyPrefix + "vault",
					Hint:        setupKeyPrefix + "vault_hint",
					Placeholder: "~/.herrscher/memory",
					Path:        true,
					Summary:     true,
				}},
				Action: setupKeyPrefix + "probe",
				Check:  contracts.SetupCheck{Reads: []string{vaultSetting}, Run: checkSetupVault},
			}},
		},
	}
}

func checkSetupVault(_ context.Context, probe contracts.SetupProbe) contracts.SetupResult {
	vault := strings.TrimSpace(probe.Values[vaultSetting])
	if vault == "" {
		return contracts.SetupResult{Message: contracts.SetupMessage{Key: setupKeyPrefix + "empty"}}
	}
	if !filepath.IsAbs(vault) {
		return unusableVault(errVaultRelative)
	}
	info, err := os.Stat(vault)
	if errors.Is(err, os.ErrNotExist) {
		if parent, parentErr := os.Stat(filepath.Dir(vault)); parentErr == nil && parent.IsDir() {
			return contracts.SetupResult{State: contracts.SetupPassed, Message: contracts.SetupMessage{Key: setupKeyPrefix + "create"}}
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
	return contracts.SetupResult{State: contracts.SetupPassed, Message: contracts.SetupMessage{Key: setupKeyPrefix + "ok"}}
}

func writeSetupFile(vault string) error {
	probe, err := os.CreateTemp(vault, ".herrscher-setup-*")
	if err != nil {
		return err
	}
	return errors.Join(probe.Close(), os.Remove(probe.Name()))
}

func unusableVault(err error) contracts.SetupResult {
	return contracts.SetupResult{Message: contracts.SetupMessage{Key: setupKeyPrefix + "bad", Params: map[string]any{"Err": err.Error()}}}
}
