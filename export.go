package erd

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
)

// Table is one flat-file table, matching a CREATE TABLE in db/schema.sql.
type Table struct {
	Name    string
	Columns []string
	Rows    [][]string
}

// DomainKey is the database ID of an entity's domain.
func DomainKey(entity, domain string) string {
	if domain == "" {
		return ""
	}
	return entity + "." + domain
}

// QuantityKey is the database ID of a cause-and-effect quantity.
func QuantityKey(r Ref) string { return DomainKey(r.Entity, r.Domain) + "." + Slug(r.Quantity) }

// Tables turns the model into rows for every table in db/schema.sql.
func (m *Model) Tables() []Table {
	str := strconv.Itoa
	boolStr := func(b bool) string { return strconv.FormatBool(b) }

	entities := Table{Name: "entities", Columns: []string{"id", "name", "description", "position"}}
	domains := Table{Name: "domains", Columns: []string{"id", "entity_id", "slug", "name", "status", "position"}}
	subs := Table{Name: "sub_domains", Columns: []string{"id", "domain_id", "parent_id", "name", "status", "position"}}

	for ei, e := range m.Catalog.Entities {
		entities.Rows = append(entities.Rows, []string{e.ID, e.Name, e.Description, str(ei + 1)})
		for di, d := range e.Domains {
			dk := DomainKey(e.ID, d.ID)
			domains.Rows = append(domains.Rows, []string{dk, e.ID, d.ID, d.Name, string(d.Status), str(di + 1)})
			used := map[string]bool{}
			var add func(prefix, parent string, items []SubDomain)
			add = func(prefix, parent string, items []SubDomain) {
				for si, s := range items {
					id := prefix + "." + s.ID
					for n := 2; used[id]; n++ {
						id = fmt.Sprintf("%s.%s-%d", prefix, s.ID, n)
					}
					used[id] = true
					subs.Rows = append(subs.Rows, []string{id, dk, parent, s.Name, string(s.Status), str(si + 1)})
					add(id, id, s.Items)
				}
			}
			add(dk, "", d.SubDomains)
		}
	}

	boundaries := Table{Name: "boundaries", Columns: []string{"id", "name", "kind", "a_entity_id", "a_domain_id", "b_entity_id", "b_domain_id", "zone_domain_id", "sharpness", "moves"}}
	gradients := Table{Name: "boundary_gradients", Columns: []string{"boundary_id", "position", "gradient"}}
	fluxes := Table{Name: "boundary_fluxes", Columns: []string{"boundary_id", "position", "kind", "direction", "note"}}
	for _, b := range m.Boundaries {
		boundaries.Rows = append(boundaries.Rows, []string{
			b.ID, b.Name, string(b.Kind),
			b.A.Entity, DomainKey(b.A.Entity, b.A.Domain),
			b.B.Entity, DomainKey(b.B.Entity, b.B.Domain),
			DomainKey("transition-zones", b.Zone), string(b.Sharpness), boolStr(b.Moves),
		})
		for i, g := range b.Gradients {
			gradients.Rows = append(gradients.Rows, []string{b.ID, str(i + 1), g})
		}
		for i, f := range b.Fluxes {
			fluxes.Rows = append(fluxes.Rows, []string{b.ID, str(i + 1), string(f.Kind), string(f.Direction), f.Note})
		}
	}

	c := m.Causality
	quantities := Table{Name: "quantities", Columns: []string{"id", "domain_id", "name"}}
	seenQ := map[string]bool{}
	addQ := func(r Ref) string {
		k := QuantityKey(r)
		if !seenQ[k] {
			seenQ[k] = true
			quantities.Rows = append(quantities.Rows, []string{k, DomainKey(r.Entity, r.Domain), r.Quantity})
		}
		return k
	}
	events := Table{Name: "events", Columns: []string{"id", "name", "quantity_id", "change"}}
	for _, e := range c.Events {
		events.Rows = append(events.Rows, []string{e.ID, e.Name, addQ(e.Starts), e.Change.String()})
	}
	links := Table{Name: "links", Columns: []string{"id", "cause_quantity_id", "effect_quantity_id", "polarity", "strength", "timescale", "via_boundary_id", "threshold", "lag", "duration", "status", "detection", "note"}}
	for _, l := range c.Links {
		links.Rows = append(links.Rows, []string{
			l.ID, addQ(l.Cause), addQ(l.Effect), string(l.Polarity), string(l.Strength), l.Timescale.String(),
			l.Via, l.Threshold, l.Lag, l.Duration, string(l.Status), l.Detection, l.Note,
		})
	}
	loops := Table{Name: "loops", Columns: []string{"id", "name", "kind", "note"}}
	loopLinks := Table{Name: "loop_links", Columns: []string{"loop_id", "position", "link_id"}}
	for _, lp := range c.Loops {
		loops.Rows = append(loops.Rows, []string{lp.ID, lp.Name, string(c.Kind(lp)), lp.Note})
		for i, id := range lp.Links {
			loopLinks.Rows = append(loopLinks.Rows, []string{lp.ID, str(i + 1), id})
		}
	}
	claims := Table{Name: "claims", Columns: []string{"id", "statement", "origin", "perceived", "verdict", "today"}}
	claimLinks := Table{Name: "claim_links", Columns: []string{"claim_id", "link_id"}}
	for _, cl := range c.Claims {
		claims.Rows = append(claims.Rows, []string{cl.ID, cl.Statement, cl.Origin, cl.Perceived, string(cl.Verdict), cl.Today})
		for _, id := range cl.Links {
			claimLinks.Rows = append(claimLinks.Rows, []string{cl.ID, id})
		}
	}

	scales := Table{Name: "scales", Columns: []string{"id", "name", "position"}}
	tunnels := Table{Name: "scale_tunnels", Columns: []string{"from_scale_id", "to_scale_id"}}
	all := []Scale{Galaxy, SolarSystem, Earth}
	for i, s := range all {
		scales.Rows = append(scales.Rows, []string{Slug(s.String()), s.String(), str(i + 1)})
	}
	for _, from := range all {
		g := &GrandObserver{level: from}
		for _, to := range all {
			if g.CanTunnel(to) {
				tunnels.Rows = append(tunnels.Rows, []string{Slug(from.String()), Slug(to.String())})
			}
		}
	}

	observers := Table{Name: "observers", Columns: []string{"id", "name", "type", "role", "notes"}}
	observations := Table{Name: "observations", Columns: []string{"id", "quantity_id", "observer_id", "observed_at", "latitude", "longitude", "altitude_m", "value", "value_text", "unit", "uncertainty", "source", "status"}}

	return []Table{
		entities, domains, subs,
		boundaries, gradients, fluxes,
		quantities, events, links, loops, loopLinks, claims, claimLinks,
		scales, tunnels,
		observers, observations,
	}
}

// ExportCSV writes one <table>.csv file per table into dir.
func (m *Model) ExportCSV(dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for _, t := range m.Tables() {
		if err := writeCSV(filepath.Join(dir, t.Name+".csv"), t); err != nil {
			return err
		}
	}
	return nil
}

func writeCSV(path string, t Table) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	w := csv.NewWriter(f)
	_ = w.Write(t.Columns)
	_ = w.WriteAll(t.Rows) // WriteAll flushes
	if err := w.Error(); err != nil {
		f.Close()
		return fmt.Errorf("%s: %w", path, err)
	}
	return f.Close()
}
