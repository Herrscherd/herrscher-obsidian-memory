package obsidian

import (
	"strings"
	"testing"

	"github.com/Herrscherd/herrscher-contracts/memory"
)

func TestKeysAWikilinkCannotCarryAreRefused(t *testing.T) {
	for _, key := range []string{"a|b", "a]b", "a[b", "a\nb", "a\rb"} {
		if err := validKey(key); err == nil {
			t.Errorf("validKey(%q) = nil, want a refusal", key)
		}
	}
	for _, key := range []string{"plain", "project/herrscher", "a-b_c.d", "élan"} {
		if err := validKey(key); err != nil {
			t.Errorf("validKey(%q) = %v, want it accepted", key, err)
		}
	}
}

func TestRecordRefusesAnUnusableLinkTarget(t *testing.T) {
	m := newTestMem(t)
	err := m.Record(t.Context(), memory.Node{
		Key:   "k",
		Body:  "hello",
		Links: []memory.Link{{To: "a|b"}},
	})
	if err == nil {
		t.Fatal("Record accepted a link target that cannot round-trip")
	}
	if !strings.Contains(err.Error(), "a|b") {
		t.Errorf("error = %v, want it to name the offending target", err)
	}
}

func TestRecordRefusesAnUnusableRelation(t *testing.T) {
	m := newTestMem(t)
	err := m.Record(t.Context(), memory.Node{
		Key:   "k",
		Body:  "hello",
		Links: []memory.Link{{To: "other", Rel: "sees]] and"}},
	})
	if err == nil {
		t.Fatal("Record accepted a relation that cannot round-trip")
	}
}

func TestAcceptedLinksRoundTrip(t *testing.T) {
	for _, l := range []memory.Link{
		{To: "plain"},
		{To: "project/herrscher", Rel: "concerne"},
		{To: "a-b_c.d"},
	} {
		n := memory.Node{Key: "k", Body: "hello", Links: []memory.Link{l}}
		got := unmarshalNode("k", []byte(marshalNode(n)))
		if len(got.Links) != 1 || got.Links[0] != l {
			t.Errorf("link %+v round-tripped to %+v", l, got.Links)
		}
	}
}
