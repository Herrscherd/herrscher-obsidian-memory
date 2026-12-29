package obsidian

import (
	"context"
	"errors"
	"strings"

	"github.com/Herrscherd/herrscher-contracts/memory"
)

func slug(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}

// InitSpec describes a project to scaffold. Org is optional; when empty the
// project lives flat under "projets/<Project>". Domain is optional; when set it
// attaches the project to a transverse domain root under "domaines/<Domain>".
type InitSpec struct {
	Org     string
	Domain  string
	Project string
	Repos   []string
	Servers []string
}

func (spec InitSpec) base() string {
	if spec.Org != "" {
		return slug(spec.Org) + "/" + slug(spec.Project)
	}
	return "projets/" + slug(spec.Project)
}

// Init scaffolds the canonical layout. It only writes nodes that do not yet exist
// (idempotent, never overwrites), and links children to their parents.
func (m *Memory) Init(ctx context.Context, spec InitSpec) error {
	if spec.Project == "" {
		return ErrNoProject
	}
	base := spec.base()
	domainKey := spec.domainKey()
	projKey := base + "/index"
	if err := m.ensureOrg(ctx, spec, base); err != nil {
		return err
	}
	if err := m.ensure(ctx, projectNode(spec, base, domainKey)); err != nil {
		return err
	}
	if err := m.ensureDomain(ctx, spec, domainKey, projKey); err != nil {
		return err
	}
	return m.ensureAll(ctx, childNodes(spec, base, projKey))
}

func (spec InitSpec) domainKey() string {
	if spec.Domain == "" {
		return ""
	}
	return "domaines/" + slug(spec.Domain) + "/index"
}

func (m *Memory) ensureOrg(ctx context.Context, spec InitSpec, base string) error {
	if spec.Org == "" {
		return nil
	}
	orgKey := slug(spec.Org) + "/index"
	if err := m.ensure(ctx, memory.Node{
		Key: orgKey, Kind: memory.KindOrganization,
		Title: spec.Org,
	}); err != nil {
		return err
	}
	return m.Links(ctx, orgKey, base+"/index", relContains)
}

func projectNode(spec InitSpec, base, domainKey string) memory.Node {
	node := memory.Node{
		Key: base + "/index", Kind: memory.KindProject,
		Title: spec.Project, Links: projectLinks(spec, base, domainKey),
	}
	if spec.Domain != "" {
		node.Meta = map[string]string{"domain": spec.Domain}
	}
	return node
}

func projectLinks(spec InitSpec, base, domainKey string) []memory.Link {
	links := make([]memory.Link, 0, 4+len(spec.Repos)+len(spec.Servers))
	if spec.Org != "" {
		links = append(links, memory.Link{To: slug(spec.Org) + "/index", Rel: relBelongsTo})
	}
	links = append(links,
		memory.Link{To: base + "/architecture", Rel: relContains},
		memory.Link{To: base + "/production", Rel: relContains})
	for _, repo := range spec.Repos {
		links = append(links, memory.Link{To: base + "/repos/" + slug(repo), Rel: relContains})
	}
	for _, server := range spec.Servers {
		links = append(links, memory.Link{To: base + "/servers/" + slug(server), Rel: relContains})
	}
	if domainKey != "" {
		links = append(links, memory.Link{To: domainKey, Rel: "in-domain"})
	}
	return links
}

func (m *Memory) ensureDomain(ctx context.Context, spec InitSpec, domainKey, projKey string) error {
	if spec.Domain == "" {
		return nil
	}
	if err := m.ensure(ctx, memory.Node{
		Key: domainKey, Kind: memory.KindDomain,
		Title: spec.Domain,
	}); err != nil {
		return err
	}
	return m.Links(ctx, domainKey, projKey, relContains)
}

func childNodes(spec InitSpec, base, projKey string) []memory.Node {
	nodes := []memory.Node{
		{
			Key: base + "/architecture", Kind: memory.KindArchitecture,
			Title: spec.Project + ": architecture", Links: belongsTo(projKey),
		},
		{
			Key: base + "/production", Kind: memory.KindProduction,
			Title: spec.Project + ": production", Links: belongsTo(projKey),
		},
	}
	for _, repo := range spec.Repos {
		nodes = append(nodes, memory.Node{
			Key: base + "/repos/" + slug(repo), Kind: memory.KindRepo,
			Title: repo, Links: belongsTo(projKey),
		})
	}
	for _, server := range spec.Servers {
		nodes = append(nodes, memory.Node{
			Key: base + "/servers/" + slug(server), Kind: memory.KindServer,
			Title: server, Links: belongsTo(projKey),
		})
	}
	return nodes
}

func belongsTo(projKey string) []memory.Link {
	return []memory.Link{{To: projKey, Rel: relBelongsTo}}
}

func (m *Memory) ensureAll(ctx context.Context, nodes []memory.Node) error {
	for _, node := range nodes {
		if err := m.ensure(ctx, node); err != nil {
			return err
		}
	}
	return nil
}

func (m *Memory) ensure(ctx context.Context, node memory.Node) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	release, err := m.begin(ctx)
	if err != nil {
		return err
	}
	err = m.ensureUnlocked(node)
	return errors.Join(err, release())
}

func (m *Memory) ensureUnlocked(node memory.Node) error {
	if _, err := m.root.Stat(keyToRel(node.Key)); err == nil {
		return nil
	}
	return m.recordUnlockedNoReload(node)
}
