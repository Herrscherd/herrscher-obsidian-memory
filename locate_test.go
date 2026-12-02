package obsidian

import (
	"context"
	"net/url"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

func TestLocateExistingNode(t *testing.T) {
	dir := t.TempDir()
	m, err := New(dir)
	if err != nil {
		t.Fatal(err)
	}
	closeOnCleanup(t, m)
	if err = m.Record(context.Background(), contracts.Node{Key: "acme/proj/fact", Kind: contracts.KindDecision, Title: "F"}); err != nil {
		t.Fatal(err)
	}
	loc, err := m.Locate(context.Background(), "acme/proj/fact")
	if err != nil {
		t.Fatal(err)
	}
	wantPath := filepath.ToSlash(filepath.Join(dir, "acme", "proj", "fact.md"))
	if runtime.GOOS == "windows" {
		wantPath = "/" + wantPath
	}
	wantFile := (&url.URL{Scheme: fileScheme, Path: wantPath}).String()
	if loc.File != wantFile {
		t.Fatalf("File = %q, want %q", loc.File, wantFile)
	}
	if !strings.Contains(loc.Obsidian, "obsidian://open?vault=") || !strings.Contains(loc.Obsidian, "file=acme%2Fproj%2Ffact") {
		t.Fatalf("Obsidian = %q", loc.Obsidian)
	}
}

func TestLocateMissingNode(t *testing.T) {
	m := mustNew(t, t.TempDir())
	closeOnCleanup(t, m)
	if _, err := m.Locate(context.Background(), "nope"); err == nil {
		t.Fatal("expected error for missing node")
	}
}

func TestLocateUnsafeKey(t *testing.T) {
	m := mustNew(t, t.TempDir())
	closeOnCleanup(t, m)
	if _, err := m.Locate(context.Background(), "../escape"); err == nil {
		t.Fatal("expected error for unsafe key")
	}
}

func TestLocateEncodesSpacesInPath(t *testing.T) {
	dir := t.TempDir() + "/My Vault"
	m, err := New(dir)
	if err != nil {
		t.Fatal(err)
	}
	closeOnCleanup(t, m)
	if err = m.Record(context.Background(), contracts.Node{Key: "a/b", Kind: contracts.KindDecision}); err != nil {
		t.Fatal(err)
	}
	loc, err := m.Locate(context.Background(), "a/b")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(loc.File, " ") {
		t.Fatalf("file URI must be encoded, got %q", loc.File)
	}
	if !strings.HasPrefix(loc.File, "file://") || !strings.HasSuffix(loc.File, "/a/b.md") {
		t.Fatalf("file URI = %q", loc.File)
	}
}

func TestFileURI(t *testing.T) {
	cases := []struct {
		name string
		path string
		want string
	}{
		{name: "unix", path: "/home/x/vault/note.md", want: "file:///home/x/vault/note.md"},
		{name: "unix double slash", path: "//etc/x.md", want: "file:////etc/x.md"},
		{name: "unix colon segment", path: "/a:b/x.md", want: "file:///a:b/x.md"},
		{name: "unix colon root segment", path: "/a:/x.md", want: "file:///a:/x.md"},
		{name: "windows", path: `C:\Users\x\vault\note.md`, want: "file:///C:/Users/x/vault/note.md"},
		{name: "windows slashes", path: "C:/Users/x/vault/note.md", want: "file:///C:/Users/x/vault/note.md"},
		{name: "unix spaces", path: "/home/x/My Vault/a b.md", want: "file:///home/x/My%20Vault/a%20b.md"},
		{name: "unix special", path: "/home/x/v#1?/50%.md", want: "file:///home/x/v%231%3F/50%25.md"},
		{name: "windows special", path: `C:\Users\x\My Vault\a#b.md`, want: "file:///C:/Users/x/My%20Vault/a%23b.md"},
		{name: "unc", path: `\\serveur\partage\vault\note.md`, want: "file://serveur/partage/vault/note.md"},
		{name: "unc spaces", path: `\\serveur\My Share\a b.md`, want: "file://serveur/My%20Share/a%20b.md"},
		{name: "unc bare host", path: `\\`, want: "file:////"},
		{name: "unc host without share", path: `\\serveur`, want: "file:////serveur"},
		{name: "unc without share", path: `\\\x`, want: "file://///x"},
		{name: "rooted without drive", path: `\foo\bar.md`, want: "file:///foo/bar.md"},
		{name: "extended drive", path: `\\?\C:\vault\a.md`, want: "file:///C:/vault/a.md"},
		{name: "extended unc", path: `\\?\UNC\serveur\partage\a.md`, want: "file://serveur/partage/a.md"},
		{name: "extended unc without share", path: `\\?\UNC\`, want: "file:////"},
		{name: "unc empty share", path: `\\serveur\\x`, want: "file:////serveur//x"},
		{name: "extended drive without slash", path: `\\?\C:`, want: "file:///C:"},
		{name: "bare drive", path: "C:", want: "file:///C:"},
		{name: "drive relative", path: "C:foo", want: "file:C:foo"},
		{name: "drive relative backslash", path: `C:foo\bar.md`, want: "file:C:foo/bar.md"},
		{name: "drive relative reserved", path: "C:a#b?c d.md", want: "file:C:a%23b%3Fc%20d.md"},
		{name: "drive relative percent", path: "C:a%b.md", want: "file:C:a%25b.md"},
		{name: "slash root colon segment", path: "/:/x", want: "file:///:/x"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := fileURI(tc.path)
			if got != tc.want {
				t.Fatalf("fileURI(%q) = %q, want %q", tc.path, got, tc.want)
			}
			u, err := url.Parse(got)
			must(t, err)
			if u.Scheme != fileScheme {
				t.Fatalf("parsed %q: scheme %q", got, u.Scheme)
			}
			if again := u.String(); again != got {
				t.Fatalf("url.Parse(%q) re-encodes as %q", got, again)
			}
		})
	}
}

func TestObsidianURIEncodesSpaces(t *testing.T) {
	got := obsidianURI("My Vault", "a b/c")
	want := "obsidian://open?vault=My%20Vault&file=a%20b%2Fc"
	if got != want {
		t.Fatalf("obsidianURI = %q, want %q", got, want)
	}
}

func TestLocateKeyWithSpaces(t *testing.T) {
	m := mustNew(t, t.TempDir())
	closeOnCleanup(t, m)
	must(t, m.Record(context.Background(), contracts.Node{Key: "a b/c", Kind: contracts.KindDecision}))
	loc, err := m.Locate(context.Background(), "a b/c")
	must(t, err)
	if strings.Contains(loc.Obsidian, "+") || !strings.Contains(loc.Obsidian, "file=a%20b%2Fc") {
		t.Fatalf("Obsidian = %q", loc.Obsidian)
	}
}
