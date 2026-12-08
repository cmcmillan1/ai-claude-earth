package erd

import (
	"strings"
	"testing"
)

func mustLoad(t *testing.T) *Model {
	t.Helper()
	m, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	return m
}

func TestCatalogHasAllAgreedEntities(t *testing.T) {
	m := mustLoad(t)
	want := map[string]int{ // entity -> domain count agreed with Chris
		"climate": 7, "weather": 7, "geology": 9, "watersheds": 9, "oceans": 10,
		"atmosphere-layers": 12, "ionosphere": 9, "crust": 11, "mantle": 12, "core": 10,
		"transition-zones": 11, "terrain": 10, "perception": 9, "timespan": 13, "observer": 10,
		"cause-and-effect": 10,
	}
	if got := len(m.Catalog.Entities); got != len(want) {
		t.Fatalf("got %d entities, want %d", got, len(want))
	}
	for id, n := range want {
		e, ok := m.Catalog.Entity(id)
		if !ok {
			t.Errorf("missing entity %q", id)
			continue
		}
		if len(e.Domains) != n {
			t.Errorf("%s: got %d domains, want %d", id, len(e.Domains), n)
		}
		for _, d := range e.Domains {
			if len(d.SubDomains) == 0 {
				t.Errorf("%s/%s has no sub-domains", id, d.ID)
			}
		}
	}
}

func TestParserKeepsParentheticalsTogether(t *testing.T) {
	m := mustLoad(t)
	w, _ := m.Catalog.Entity("watersheds")
	d, ok := w.Domain("water-properties-and-state")
	if !ok {
		t.Fatal("missing water-properties-and-state")
	}
	if len(d.SubDomains) != 3 || !strings.HasPrefix(d.SubDomains[0].Name, "salinity (fresh, brackish, saline") {
		t.Errorf("unexpected split: %+v", d.SubDomains)
	}
}

func TestStatusTags(t *testing.T) {
	m := mustLoad(t)
	obs, _ := m.Catalog.Entity("observer")
	g, _ := obs.Domain("the-grand-observer")
	if g.Status != Theoretical {
		t.Errorf("grand observer status = %s", g.Status)
	}
	for _, s := range g.SubDomains {
		if s.Status != Theoretical {
			t.Errorf("grand observer item %q should inherit theoretical, got %s", s.Name, s.Status)
		}
	}

	ts, _ := m.Catalog.Entity("timespan")
	cm, _ := ts.Domain("cosmic-motion")
	if cm.Status != Established {
		t.Errorf("cosmic motion domain should be established, got %s", cm.Status)
	}
	last := cm.SubDomains[len(cm.SubDomains)-1]
	if last.Status != Speculative || strings.Contains(last.Name, "*") {
		t.Errorf("last cosmic-motion item = %+v, want speculative with tag stripped", last)
	}
}

func TestNestedSubDomains(t *testing.T) {
	m := mustLoad(t)
	p, _ := m.Catalog.Entity("perception")
	d, _ := p.Domain("animal-and-non-human-perception")
	var mig *SubDomain
	for i := range d.SubDomains {
		if d.SubDomains[i].ID == "migration-patterns-and-frequencies" {
			mig = &d.SubDomains[i]
		}
	}
	if mig == nil || len(mig.Items) != 4 {
		t.Fatalf("migration sub-domain missing or wrong items: %+v", mig)
	}
}

func TestParseErrors(t *testing.T) {
	if _, err := ParseDomainMap("just prose"); err == nil {
		t.Error("expected error for a document with no entities")
	}
	if _, err := ParseDomainMap("## A\n1. **x**: y\n## A\n"); err == nil {
		t.Error("expected error for duplicate entity")
	}
}

func TestBoundariesValidate(t *testing.T) {
	m := mustLoad(t)
	bad := *m
	bad.Boundaries = append([]Boundary{}, m.Boundaries...)
	bad.Boundaries = append(bad.Boundaries, Boundary{ID: "x", Kind: Physical, A: Endpoint{"core", ""}, B: Endpoint{"nowhere", ""}})
	if err := bad.Validate(); err == nil {
		t.Error("expected unknown entity error")
	}
	bad.Boundaries[len(bad.Boundaries)-1] = Boundary{ID: "x", Kind: Physical, A: Endpoint{"core", "no-such-domain"}, B: Endpoint{"mantle", ""}}
	if err := bad.Validate(); err == nil {
		t.Error("expected unknown domain error")
	}
	bad.Boundaries[len(bad.Boundaries)-1] = Boundary{ID: "moho", Kind: Physical, A: Endpoint{"core", ""}, B: Endpoint{"mantle", ""}}
	if err := bad.Validate(); err == nil {
		t.Error("expected duplicate boundary error")
	}
}

func TestEveryEarthEntityIsConnected(t *testing.T) {
	m := mustLoad(t)
	for _, e := range m.Catalog.Entities {
		if e.ID == "transition-zones" || e.ID == "cause-and-effect" { // describe links, not places
			continue
		}
		if _, err := m.Path("core", e.ID); err != nil {
			t.Errorf("core cannot reach %s: %v", e.ID, err)
		}
	}
}

func TestNeighborsAndBetween(t *testing.T) {
	m := mustLoad(t)
	n := m.Neighbors("mantle")
	if strings.Join(n, ",") != "core,crust,geology" {
		t.Errorf("mantle neighbors = %v", n)
	}
	if b := m.Between("oceans", "atmosphere-layers"); len(b) != 1 || b[0].ID != "sea-surface" {
		t.Errorf("oceans/atmosphere boundary = %+v", b)
	}
}

func TestPath(t *testing.T) {
	m := mustLoad(t)
	route, err := m.Path("core", "crust")
	if err != nil {
		t.Fatal(err)
	}
	if len(route) != 2 || route[0].Boundary.ID != "core-mantle-boundary" || route[1].Boundary.ID != "moho" {
		t.Errorf("core->crust route = %+v", route)
	}
	if route[0].From != "core" || route[1].To != "crust" {
		t.Errorf("route direction wrong: %+v", route)
	}
	if _, err := m.Path("core", "atlantis"); err == nil {
		t.Error("expected unknown entity error")
	}
	if r, err := m.Path("core", "core"); err != nil || len(r) != 0 {
		t.Errorf("self path = %v, %v", r, err)
	}
}

func TestGrandObserverTunnelsOnlyToAdjacentLevels(t *testing.T) {
	g, err := NewGrandObserver(Galaxy)
	if err != nil {
		t.Fatal(err)
	}
	if err := g.Tunnel(Earth); err == nil {
		t.Error("galaxy -> earth should be refused (skips the solar system)")
	}
	if err := g.Tunnel(Galaxy); err == nil {
		t.Error("tunneling to the current level should be refused")
	}
	if err := g.Tunnel(SolarSystem); err != nil {
		t.Errorf("galaxy -> solar system: %v", err)
	}
	if err := g.Tunnel(Earth); err != nil {
		t.Errorf("solar system -> earth: %v", err)
	}
	if g.Tunnel(Scale(3)) == nil {
		t.Error("tunneling past Earth should be refused")
	}
	if g.Level() != Earth {
		t.Errorf("level = %v", g.Level())
	}
	if _, err := NewGrandObserver(Scale(-1)); err == nil {
		t.Error("expected invalid scale error")
	}
}
