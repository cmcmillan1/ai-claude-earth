package erd

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// arrayDepth is how many arrays are nested inside each other in v.
func arrayDepth(v any) int {
	switch t := v.(type) {
	case []any:
		max := 0
		for _, e := range t {
			if d := arrayDepth(e); d > max {
				max = d
			}
		}
		return max + 1
	case map[string]any:
		max := 0
		for _, e := range t {
			if d := arrayDepth(e); d > max {
				max = d
			}
		}
		return max
	}
	return 0
}

func mustRead(t *testing.T, path string) []Doc {
	t.Helper()
	d, err := readJSONL(path)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func export(t *testing.T, m *Model, dir string, at time.Time) ExportStats {
	t.Helper()
	st, err := m.ExportJSON(dir, ExportOptions{Now: at, Source: "test"})
	if err != nil {
		t.Fatal(err)
	}
	return st
}

func TestJSONExport(t *testing.T) {
	m := mustLoad(t)
	dir := t.TempDir()
	export(t, m, dir, time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC))

	ids := map[string]map[string]bool{}
	for _, name := range CollectionNames {
		path := filepath.Join(dir, name+".jsonl")
		if _, err := os.Stat(path); err != nil {
			t.Errorf("missing %s", path)
			continue
		}
		ids[name] = map[string]bool{}
		for _, d := range mustRead(t, path) {
			id, ok := d["_id"].(string)
			if !ok || id == "" {
				t.Errorf("%s: document without string _id: %v", name, d)
			}
			if ids[name][id] {
				t.Errorf("%s: duplicate _id %q", name, id)
			}
			ids[name][id] = true
			// Chris's rule: no arrays nested more than 3 deep.
			if depth := arrayDepth(d); depth > 3 {
				t.Errorf("%s/%s: arrays nested %d deep, max is 3", name, id, depth)
			}
		}
	}
	if len(ids["entities"]) != 16 {
		t.Errorf("got %d entities", len(ids["entities"]))
	}
	if len(ids["units"]) < 150 {
		t.Errorf("got %d units, want at least 150", len(ids["units"]))
	}

	for _, q := range mustRead(t, filepath.Join(dir, "quantities.jsonl")) {
		if !ids["units"][q["unit"].(string)] {
			t.Errorf("quantity %v: unit %v not in units", q["_id"], q["unit"])
		}
		if _, ok := q["createdAt"].(map[string]any)["$date"]; !ok {
			t.Errorf("quantity %v: createdAt is not an Extended JSON date", q["_id"])
		}
	}
	for _, l := range mustRead(t, filepath.Join(dir, "links.jsonl")) {
		for _, k := range []string{"cause", "effect"} {
			if !ids["quantities"][l[k].(string)] {
				t.Errorf("link %v: %s %v not in quantities", l["_id"], k, l[k])
			}
		}
	}
	if len(ids["provenance"]) == 0 {
		t.Error("first export should record inserts in provenance")
	}
}

func TestExportTracksChanges(t *testing.T) {
	m := mustLoad(t)
	dir := t.TempDir()
	t1 := time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC)
	first := export(t, m, dir, t1)
	if first.Inserted == 0 || first.Updated != 0 {
		t.Fatalf("first export stats %+v", first)
	}

	// Same model again: nothing changes, timestamps stay put.
	second := export(t, m, dir, t1.Add(time.Hour))
	if second.Inserted+second.Updated+second.Deleted != 0 {
		t.Errorf("unchanged model produced changes: %+v", second)
	}
	provAfterSecond := len(mustRead(t, filepath.Join(dir, "provenance.jsonl")))

	// Change one link and drop one lore entry.
	m.Causality.Links[0].Note = "edited"
	m.Causality.Lore = m.Causality.Lore[1:]
	third := export(t, m, dir, t1.Add(2*time.Hour))
	if third.Updated != 1 || third.Deleted != 1 {
		t.Errorf("third export stats %+v", third)
	}
	prov := mustRead(t, filepath.Join(dir, "provenance.jsonl"))
	if len(prov) != provAfterSecond+2 {
		t.Errorf("provenance grew by %d, want 2", len(prov)-provAfterSecond)
	}
	for _, l := range mustRead(t, filepath.Join(dir, "links.jsonl")) {
		if l["_id"] == m.Causality.Links[0].ID {
			if l["version"].(float64) != 2 {
				t.Errorf("edited link version = %v, want 2", l["version"])
			}
			if l["createdAt"].(map[string]any)["$date"] == l["updatedAt"].(map[string]any)["$date"] {
				t.Error("edited link should keep createdAt and move updatedAt")
			}
		}
	}

	// Data collections survive exports untouched.
	obs := filepath.Join(dir, "observations.jsonl")
	if err := os.WriteFile(obs, []byte(`{"_id":"o1","quantity":"x"}`+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	export(t, m, dir, t1.Add(3*time.Hour))
	if got := mustRead(t, obs); len(got) != 1 || got[0]["_id"] != "o1" {
		t.Errorf("observations were not carried over: %v", got)
	}
}

func TestUnitsAndSpectrumValidate(t *testing.T) {
	m := mustLoad(t)
	units := DefaultUnits()
	units = append(units, Unit{ID: "bad", SIUnit: "nope", Scale: Linear, ToSI: &ToSI{Factor: 1}})
	if ValidateUnits(units, m.Catalog) == nil {
		t.Error("expected unknown SI unit error")
	}
	bands := DefaultSpectrum()
	bands = append(bands, band("x", "x", "electromagnetic", "visible", 1, 2, "", nil, nil))
	if ValidateSpectrum(bands, m.Catalog) == nil {
		t.Error("expected child-outside-parent error")
	}
}

func TestConversions(t *testing.T) {
	byID := map[string]Unit{}
	for _, u := range DefaultUnits() {
		byID[u.ID] = u
	}
	conv := func(id string, v float64) float64 { u := byID[id]; return v*u.ToSI.Factor + u.ToSI.Offset }
	near := func(a, b float64) bool { d := a - b; return d < 1e-6*b && d > -1e-6*b }
	if got := conv("degF", 32); !near(got, 273.15) {
		t.Errorf("32 °F = %v K", got)
	}
	if got := conv("degC", 100); !near(got, 373.15) {
		t.Errorf("100 °C = %v K", got)
	}
	if got := conv("knot", 1); !near(got, 0.514444) {
		t.Errorf("1 kn = %v m/s", got)
	}
	vis := DefaultSpectrum()
	for _, b := range vis {
		if b.ID == "visible" && (b.WavelengthM.Min < 379e-9 || b.WavelengthM.Max > 781e-9) {
			t.Errorf("visible wavelengths %+v", b.WavelengthM)
		}
	}
}
