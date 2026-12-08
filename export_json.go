package erd

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"
)

// ExportOptions describe who is exporting and from what source, for provenance.
type ExportOptions struct {
	Now       time.Time
	Actor     string // e.g. "erd export"
	ActorType string // person, agent, job or import
	Source    string // e.g. "git:661fcb7"
}

// ExportStats counts what an export changed.
type ExportStats struct {
	Inserted, Updated, Deleted, Unchanged int
	Batch                                 string
}

// Doc is one JSON document.
type Doc = map[string]any

// Bookkeeping fields every model document carries. They are ignored when
// deciding whether a document changed.
var bookkeeping = []string{"createdAt", "updatedAt", "version"}

// DateJSON writes a date as MongoDB Extended JSON, {"$date": "..."}, which
// mongoimport and FerretDB load as a real date. Other tools can read the
// ISO 8601 string inside.
func DateJSON(t time.Time) Doc { return Doc{"$date": t.UTC().Format(time.RFC3339)} }

// ExportJSON writes every collection as a JSON Lines file into dir. If dir
// already holds an earlier export, unchanged documents keep their timestamps,
// changed ones get a new updatedAt and version, and every insert, update and
// delete is appended to provenance.jsonl. Data collections (observers,
// observations, cold_storage) are carried over as they are.
func (m *Model) ExportJSON(dir string, opt ExportOptions) (ExportStats, error) {
	if opt.Now.IsZero() {
		opt.Now = time.Now()
	}
	if opt.Actor == "" {
		opt.Actor, opt.ActorType = "erd export", "job"
	}
	now := DateJSON(opt.Now)
	st := ExportStats{Batch: opt.Now.UTC().Format("20060102T150405Z")}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return st, err
	}
	prov, err := readJSONL(filepath.Join(dir, "provenance.jsonl"))
	if err != nil {
		return st, err
	}
	seq := 0
	record := func(coll, id, op string, version int, changes []Doc) {
		seq++
		prov = append(prov, Doc{
			"_id": fmt.Sprintf("%s-%04d", st.Batch, seq), "at": now,
			"collection": coll, "docId": id, "op": op,
			"actor":  Doc{"type": opt.ActorType, "name": opt.Actor},
			"source": Doc{"kind": "export", "ref": opt.Source},
			"reason": "model export", "changes": changes, "version": version, "batch": st.Batch,
		})
	}

	for _, c := range m.Collections() {
		path := filepath.Join(dir, c.Name+".jsonl")
		old, err := readJSONL(path)
		if err != nil {
			return st, err
		}
		oldByID := map[string]Doc{}
		for _, d := range old {
			id, _ := d["_id"].(string)
			oldByID[id] = d
		}
		var out []Doc
		seen := map[string]bool{}
		for _, typed := range c.Docs {
			d, err := toDoc(typed)
			if err != nil {
				return st, err
			}
			id := d["_id"].(string)
			seen[id] = true
			prev, existed := oldByID[id]
			switch {
			case !existed:
				d["createdAt"], d["updatedAt"], d["version"] = now, now, 1
				record(c.Name, id, "insert", 1, []Doc{})
				st.Inserted++
			default:
				changes := diff(prev, d)
				ver := intOf(prev["version"], 1)
				d["createdAt"] = orDefault(prev["createdAt"], now)
				if len(changes) == 0 {
					d["updatedAt"], d["version"] = orDefault(prev["updatedAt"], now), ver
					st.Unchanged++
				} else {
					d["updatedAt"], d["version"] = now, ver+1
					record(c.Name, id, "update", ver+1, changes)
					st.Updated++
				}
			}
			out = append(out, d)
		}
		for _, d := range old {
			id, _ := d["_id"].(string)
			if !seen[id] {
				before, _ := json.Marshal(stripBookkeeping(d))
				record(c.Name, id, "delete", intOf(d["version"], 1)+1, []Doc{{"path": "", "before": string(before), "after": ""}})
				st.Deleted++
			}
		}
		if err := writeJSONL(path, out); err != nil {
			return st, err
		}
	}
	for _, name := range DataCollections {
		path := filepath.Join(dir, name+".jsonl")
		if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
			if err := writeJSONL(path, nil); err != nil {
				return st, err
			}
		}
	}
	return st, writeJSONL(filepath.Join(dir, "provenance.jsonl"), prov)
}

// diff lists the top-level fields that changed, ignoring bookkeeping. Values
// are stored as JSON text so provenance never nests arrays deeply.
func diff(old, cur Doc) []Doc {
	keys := map[string]bool{}
	for k := range old {
		keys[k] = true
	}
	for k := range cur {
		keys[k] = true
	}
	var names []string
	for k := range keys {
		names = append(names, k)
	}
	sort.Strings(names)
	var out []Doc
	for _, k := range names {
		if isBookkeeping(k) {
			continue
		}
		a, _ := canonical(old[k])
		b, _ := canonical(cur[k])
		if !bytes.Equal(a, b) {
			out = append(out, Doc{"path": k, "before": string(a), "after": string(b)})
		}
	}
	return out
}

func isBookkeeping(k string) bool {
	for _, b := range bookkeeping {
		if k == b {
			return true
		}
	}
	return false
}

func stripBookkeeping(d Doc) Doc {
	out := Doc{}
	for k, v := range d {
		if !isBookkeeping(k) {
			out[k] = v
		}
	}
	return out
}

// canonical renders a value as JSON with sorted keys; missing values are "".
func canonical(v any) ([]byte, error) {
	if v == nil {
		return nil, nil
	}
	return json.Marshal(v) // encoding/json sorts map keys
}

func toDoc(v any) (Doc, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	var d Doc
	err = json.Unmarshal(raw, &d)
	return d, err
}

func intOf(v any, def int) int {
	if f, ok := v.(float64); ok {
		return int(f)
	}
	return def
}

func orDefault(v any, def any) any {
	if v == nil {
		return def
	}
	return v
}

func readJSONL(path string) ([]Doc, error) {
	f, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var docs []Doc
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<26)
	for n := 1; sc.Scan(); n++ {
		line := bytes.TrimSpace(sc.Bytes())
		if len(line) == 0 {
			continue
		}
		var d Doc
		if err := json.Unmarshal(line, &d); err != nil {
			return nil, fmt.Errorf("%s:%d: %w", path, n, err)
		}
		docs = append(docs, d)
	}
	return docs, sc.Err()
}

func writeJSONL(path string, docs []Doc) error {
	tmp := path + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	w := bufio.NewWriter(f)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	for _, d := range docs {
		if err := enc.Encode(d); err != nil {
			f.Close()
			return err
		}
	}
	if err := w.Flush(); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
