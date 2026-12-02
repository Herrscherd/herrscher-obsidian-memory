package obsidian

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"path/filepath"
	"strings"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

const fileScheme = "file"

var _ contracts.Locator = (*Memory)(nil)

// Locate renvoie les URIs ouvrables de la note du Key. La mémoire résout
// elle-même son chemin (aucun caller ne devine le stockage). Erreur si le Key
// est invalide ou si la note n'existe pas.
func (m *Memory) Locate(ctx context.Context, key string) (contracts.Location, error) {
	if err := ctx.Err(); err != nil {
		return contracts.Location{}, err
	}
	if err := validKey(key); err != nil {
		return contracts.Location{}, err
	}
	release, err := m.begin(ctx)
	if err != nil {
		return contracts.Location{}, err
	}
	loc, err := m.locateUnlocked(key)
	return loc, errors.Join(err, release())
}

func (m *Memory) locateUnlocked(key string) (contracts.Location, error) {
	rel := keyToRel(key)
	file, err := m.root.Open(rel)
	if err != nil {
		return contracts.Location{}, fmt.Errorf("obsidian: locate %q: %w", key, err)
	}
	if err = file.Close(); err != nil {
		return contracts.Location{}, fmt.Errorf("obsidian: locate %q: %w", key, err)
	}
	abs := filepath.Join(m.root.Name(), rel)
	vault := filepath.Base(m.root.Name())
	return contracts.Location{
		Obsidian: obsidianURI(vault, key),
		File:     fileURI(abs),
	}, nil
}

func obsidianURI(vault, key string) string {
	return "obsidian://open?vault=" + queryEscape(vault) + "&file=" + queryEscape(key)
}

func queryEscape(s string) string {
	return strings.ReplaceAll(url.QueryEscape(s), "+", "%20")
}

func fileURI(path string) string {
	path = stripExtendedPrefix(path)
	if unc, ok := parseUNC(path); ok {
		return (&url.URL{Scheme: fileScheme, Host: unc.host, Path: "/" + unc.rest}).String()
	}
	if isDrivePath(path) {
		return (&url.URL{Scheme: fileScheme, Path: "/" + toSlashes(path)}).String()
	}
	if isDriveRelativePath(path) {
		return (&url.URL{Scheme: fileScheme, Opaque: escapedPath(toSlashes(path))}).String()
	}
	if strings.HasPrefix(path, `\`) {
		path = toSlashes(path)
	}
	return (&url.URL{Scheme: fileScheme, Path: path}).String()
}

type uncPath struct {
	host string
	rest string
}

func parseUNC(path string) (uncPath, bool) {
	body, ok := strings.CutPrefix(path, `\\`)
	if !ok {
		return uncPath{}, false
	}
	host, rest, _ := strings.Cut(toSlashes(body), "/")
	share, _, _ := strings.Cut(rest, "/")
	return uncPath{host: host, rest: rest}, host != "" && share != ""
}

func stripExtendedPrefix(path string) string {
	if rest, ok := strings.CutPrefix(path, `\\?\UNC\`); ok {
		return `\\` + rest
	}
	if rest, ok := strings.CutPrefix(path, `\\?\`); ok {
		return rest
	}
	return path
}

func escapedPath(path string) string {
	return (&url.URL{Path: path}).EscapedPath()
}

func toSlashes(path string) string {
	return strings.ReplaceAll(path, `\`, "/")
}

func isDrivePath(path string) bool {
	return hasDriveLetter(path) && (len(path) == 2 || isSeparator(path[2]))
}

func isDriveRelativePath(path string) bool {
	return hasDriveLetter(path) && len(path) > 2 && !isSeparator(path[2])
}

func hasDriveLetter(path string) bool {
	if len(path) < 2 || path[1] != ':' {
		return false
	}
	letter := path[0]
	return ('a' <= letter && letter <= 'z') || ('A' <= letter && letter <= 'Z')
}

func isSeparator(c byte) bool {
	return c == '\\' || c == '/'
}
