package erd

import (
	"encoding/json"
)

// DomainKey is the stored ID of an entity's domain, e.g. "oceans.seafloor".
func DomainKey(entity, domain string) string {
	if domain == "" {
		return ""
	}
	return entity + "." + domain
}

// QuantityKey is the stored ID of a quantity, e.g.
// "oceans.physical-properties.surface-salinity".
func QuantityKey(r Ref) string { return DomainKey(r.Entity, r.Domain) + "." + Slug(r.Quantity) }

// Document shapes for JSON export. Every document carries a string _id so
// the files load into MongoDB (mongoimport), and into other document or
// JSON-aware stores (CouchDB, PostgreSQL jsonb, DuckDB, SQLite JSON1) as is.
// Related documents refer to each other by _id.

// EntityDoc embeds an entity's domains and sub-domains as one tree.
type EntityDoc struct {
	ID          string      `json:"_id"`
	Name        string      `json:"name"`
	Description string      `json:"description,omitempty"`
	Position    int         `json:"position"`
	Domains     []DomainDoc `json:"domains"`
}

// DomainDoc is a domain inside an EntityDoc.
type DomainDoc struct {
	ID         string         `json:"id"` // '<entity>.<domain>', referenced by other collections
	Slug       string         `json:"slug"`
	Name       string         `json:"name"`
	Status     Status         `json:"status"`
	SubDomains []SubDomainDoc `json:"subDomains"`
}

// SubDomainDoc is a sub-domain, with nested items for finer detail.
type SubDomainDoc struct {
	ID     string         `json:"id"`
	Name   string         `json:"name"`
	Status Status         `json:"status"`
	Items  []SubDomainDoc `json:"items,omitempty"`
}

// EndpointDoc is one side of a boundary.
type EndpointDoc struct {
	Entity string `json:"entity"`
	Domain string `json:"domain,omitempty"`
}

// BoundaryDoc is where two entities meet.
type BoundaryDoc struct {
	ID        string      `json:"_id"`
	Name      string      `json:"name"`
	Kind      Kind        `json:"kind"`
	A         EndpointDoc `json:"a"`
	B         EndpointDoc `json:"b"`
	Zone      string      `json:"zone,omitempty"`
	Sharpness Sharpness   `json:"sharpness,omitempty"`
	Moves     bool        `json:"moves"`
	Gradients []string    `json:"gradients"`
	Fluxes    []Flux      `json:"fluxes"`
}

// QuantityDoc is a measurable quantity that links and observations point at.
type QuantityDoc struct {
	ID     string `json:"_id"`
	Entity string `json:"entity"`
	Domain string `json:"domain"`
	Name   string `json:"name"`
	Unit   string `json:"unit"`
}

// EventDoc starts a cause-and-effect trace.
type EventDoc struct {
	ID       string `json:"_id"`
	Name     string `json:"name"`
	Quantity string `json:"quantity"`
	Change   Change `json:"change"`
}

// LinkDoc is one cause leading to one effect.
type LinkDoc struct {
	ID        string    `json:"_id"`
	Cause     string    `json:"cause"`
	Effect    string    `json:"effect"`
	Polarity  Polarity  `json:"polarity"`
	Strength  Strength  `json:"strength"`
	Timescale Timescale `json:"timescale"`
	Via       string    `json:"via,omitempty"`
	Threshold string    `json:"threshold,omitempty"`
	Lag       string    `json:"lag,omitempty"`
	Duration  string    `json:"duration,omitempty"`
	Status    Status    `json:"status"`
	Detection string    `json:"detection,omitempty"`
	Note      string    `json:"note,omitempty"`
}

// LoopDoc is a feedback loop.
type LoopDoc struct {
	ID    string   `json:"_id"`
	Name  string   `json:"name"`
	Kind  LoopKind `json:"kind"`
	Links []string `json:"links"`
	Note  string   `json:"note,omitempty"`
}

// LoreDoc is a historical belief and how it holds today.
type LoreDoc struct {
	ID         string   `json:"_id"`
	Statement  string   `json:"statement"`
	Origin     string   `json:"origin"`
	OriginYear int      `json:"originYear,omitempty"`
	Perceived  string   `json:"perceived,omitempty"`
	Verdict    Verdict  `json:"verdict"`
	Today      string   `json:"today"`
	Links      []string `json:"links"`
}

// ScaleDoc is one of the grand observer's levels.
type ScaleDoc struct {
	ID        string   `json:"_id"`
	Name      string   `json:"name"`
	Position  int      `json:"position"`
	TunnelsTo []string `json:"tunnelsTo"`
}

// Collection is a named set of documents.
type Collection struct {
	Name string
	Docs []any
}

// ModelCollections are generated from the Go model and docs/domain-map.md.
var ModelCollections = []string{
	"entities", "boundaries", "quantities", "events", "links", "loops", "lore", "scales",
	"units", "spectrum_bands",
}

// DataCollections hold real data. Exports carry them over untouched.
var DataCollections = []string{"observers", "observations", "cold_storage", "erd_claude_sessions"}

// CollectionNames lists every collection, ending with provenance.
var CollectionNames = append(append(append([]string{}, ModelCollections...), DataCollections...), "provenance")

// Collections turns the model into JSON documents, one collection per kind.
// Timestamps, versions and provenance are added by ExportJSON.
func (m *Model) Collections() []Collection {
	var entities []any
	for ei, e := range m.Catalog.Entities {
		doc := EntityDoc{ID: e.ID, Name: e.Name, Description: e.Description, Position: ei + 1}
		for _, d := range e.Domains {
			dk := DomainKey(e.ID, d.ID)
			used := map[string]bool{}
			var conv func(prefix string, items []SubDomain) []SubDomainDoc
			conv = func(prefix string, items []SubDomain) []SubDomainDoc {
				out := []SubDomainDoc{}
				for _, s := range items {
					id := uniqueID(used, prefix+"."+s.ID)
					out = append(out, SubDomainDoc{ID: id, Name: s.Name, Status: s.Status, Items: nilIfEmpty(conv(id, s.Items))})
				}
				return out
			}
			doc.Domains = append(doc.Domains, DomainDoc{ID: dk, Slug: d.ID, Name: d.Name, Status: d.Status, SubDomains: conv(dk, d.SubDomains)})
		}
		entities = append(entities, doc)
	}

	var boundaries []any
	for _, b := range m.Boundaries {
		boundaries = append(boundaries, BoundaryDoc{
			ID: b.ID, Name: b.Name, Kind: b.Kind,
			A:    EndpointDoc{b.A.Entity, DomainKey(b.A.Entity, b.A.Domain)},
			B:    EndpointDoc{b.B.Entity, DomainKey(b.B.Entity, b.B.Domain)},
			Zone: DomainKey("transition-zones", b.Zone), Sharpness: b.Sharpness, Moves: b.Moves,
			Gradients: orEmpty(b.Gradients), Fluxes: b.Fluxes,
		})
	}

	c := m.Causality
	var quantities []any
	seen := map[string]bool{}
	q := func(r Ref) string {
		k := QuantityKey(r)
		if !seen[k] {
			seen[k] = true
			quantities = append(quantities, QuantityDoc{ID: k, Entity: r.Entity, Domain: DomainKey(r.Entity, r.Domain), Name: r.Quantity, Unit: c.Units[k]})
		}
		return k
	}
	var events, links, loops, lore []any
	for _, e := range c.Events {
		events = append(events, EventDoc{ID: e.ID, Name: e.Name, Quantity: q(e.Starts), Change: e.Change})
	}
	for _, l := range c.Links {
		links = append(links, LinkDoc{
			ID: l.ID, Cause: q(l.Cause), Effect: q(l.Effect), Polarity: l.Polarity, Strength: l.Strength,
			Timescale: l.Timescale, Via: l.Via, Threshold: l.Threshold, Lag: l.Lag, Duration: l.Duration,
			Status: l.Status, Detection: l.Detection, Note: l.Note,
		})
	}
	for _, lp := range c.Loops {
		loops = append(loops, LoopDoc{ID: lp.ID, Name: lp.Name, Kind: c.Kind(lp), Links: lp.Links, Note: lp.Note})
	}
	for _, cl := range c.Lore {
		lore = append(lore, LoreDoc{ID: cl.ID, Statement: cl.Statement, Origin: cl.Origin, OriginYear: cl.OriginYear, Perceived: cl.Perceived,
			Verdict: cl.Verdict, Today: cl.Today, Links: orEmpty(cl.Links)})
	}

	var scales []any
	all := []Scale{Galaxy, SolarSystem, Earth}
	for i, s := range all {
		g := &GrandObserver{level: s}
		doc := ScaleDoc{ID: Slug(s.String()), Name: s.String(), Position: i + 1, TunnelsTo: []string{}}
		for _, to := range all {
			if g.CanTunnel(to) {
				doc.TunnelsTo = append(doc.TunnelsTo, Slug(to.String()))
			}
		}
		scales = append(scales, doc)
	}

	var units, bands []any
	for _, u := range DefaultUnits() {
		units = append(units, u)
	}
	for _, b := range DefaultSpectrum() {
		bands = append(bands, b)
	}

	docs := map[string][]any{
		"entities": entities, "boundaries": boundaries, "quantities": quantities, "events": events,
		"links": links, "loops": loops, "lore": lore, "scales": scales, "units": units, "spectrum_bands": bands,
	}
	out := make([]Collection, 0, len(ModelCollections))
	for _, n := range ModelCollections {
		out = append(out, Collection{Name: n, Docs: docs[n]})
	}
	return out
}

func uniqueID(used map[string]bool, id string) string {
	base := id
	for n := 2; used[id]; n++ {
		id = base + "-" + itoa(n)
	}
	used[id] = true
	return id
}

func itoa(n int) string { b, _ := json.Marshal(n); return string(b) }

func orEmpty(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

func nilIfEmpty(s []SubDomainDoc) []SubDomainDoc {
	if len(s) == 0 {
		return nil
	}
	return s
}
