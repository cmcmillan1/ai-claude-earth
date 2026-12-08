package erd

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// schemaColumns reads table -> column names from db/schema.sql.
func schemaColumns(t *testing.T) map[string][]string {
	t.Helper()
	raw, err := os.ReadFile("db/schema.sql")
	if err != nil {
		t.Fatal(err)
	}
	reTable := regexp.MustCompile(`(?s)CREATE TABLE (\w+) \((.*?)\n\);`)
	reCol := regexp.MustCompile(`^\s+([a-z_]+)\s+(TEXT|INTEGER|REAL|BOOLEAN)\b`)
	out := map[string][]string{}
	for _, m := range reTable.FindAllStringSubmatch(string(raw), -1) {
		for _, line := range strings.Split(m[2], "\n") {
			if c := reCol.FindStringSubmatch(line); c != nil {
				out[m[1]] = append(out[m[1]], c[1])
			}
		}
	}
	return out
}

func TestTablesMatchSchema(t *testing.T) {
	m := mustLoad(t)
	schema := schemaColumns(t)
	tables := m.Tables()
	if len(tables) != len(schema) {
		t.Errorf("model exports %d tables, schema has %d", len(tables), len(schema))
	}
	for _, tb := range tables {
		cols, ok := schema[tb.Name]
		if !ok {
			t.Errorf("table %s missing from schema", tb.Name)
			continue
		}
		if strings.Join(cols, ",") != strings.Join(tb.Columns, ",") {
			t.Errorf("%s columns\n model:  %v\n schema: %v", tb.Name, tb.Columns, cols)
		}
		for _, r := range tb.Rows {
			if len(r) != len(tb.Columns) {
				t.Fatalf("%s row has %d values, want %d: %v", tb.Name, len(r), len(tb.Columns), r)
			}
		}
	}
}

func TestPrimaryKeysUnique(t *testing.T) {
	m := mustLoad(t)
	for _, tb := range m.Tables() {
		if tb.Columns[0] != "id" {
			continue
		}
		seen := map[string]bool{}
		for _, r := range tb.Rows {
			if seen[r[0]] {
				t.Errorf("%s: duplicate id %q", tb.Name, r[0])
			}
			seen[r[0]] = true
		}
	}
}

func TestExportCSV(t *testing.T) {
	m := mustLoad(t)
	dir := t.TempDir()
	if err := m.ExportCSV(dir); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(filepath.Join(dir, "entities.csv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows, err := csv.NewReader(f).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 17 || rows[1][0] != "climate" {
		t.Errorf("entities.csv: %d rows, first %v", len(rows), rows[1])
	}
}
