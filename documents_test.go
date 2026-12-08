package erd

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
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

// readJSONL reads every document in a JSON Lines file.
func readJSONL(t *testing.T, path string) []map[string]any {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var docs []map[string]any
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<24)
	for sc.Scan() {
		var d map[string]any
		if err := json.Unmarshal(sc.Bytes(), &d); err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		docs = append(docs, d)
	}
	return docs
}

func TestJSONExport(t *testing.T) {
	m := mustLoad(t)
	dir := t.TempDir()
	if err := m.ExportJSON(dir); err != nil {
		t.Fatal(err)
	}
	ids := map[string]map[string]bool{}
	for _, name := range CollectionNames {
		docs := readJSONL(t, filepath.Join(dir, name+".jsonl"))
		ids[name] = map[string]bool{}
		for _, d := range docs {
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

	// Every reference resolves.
	for _, l := range readJSONL(t, filepath.Join(dir, "links.jsonl")) {
		for _, k := range []string{"cause", "effect"} {
			if !ids["quantities"][l[k].(string)] {
				t.Errorf("link %v: %s %v not in quantities", l["_id"], k, l[k])
			}
		}
		if v, ok := l["via"].(string); ok && !ids["boundaries"][v] {
			t.Errorf("link %v: via %q not in boundaries", l["_id"], v)
		}
	}
	for _, lp := range readJSONL(t, filepath.Join(dir, "loops.jsonl")) {
		for _, id := range lp["links"].([]any) {
			if !ids["links"][id.(string)] {
				t.Errorf("loop %v: link %v missing", lp["_id"], id)
			}
		}
	}
}
