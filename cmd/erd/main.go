// Command erd prints Erd's entity model, or exports it as JSON for a client.
//
//	erd               summary of entities and boundaries
//	erd json          full model as JSON
//	erd path A B      boundaries crossed travelling from entity A to entity B
//	erd events        events that can be traced
//	erd trace EVENT [HORIZON]
//	                  everything one event sets off, step by step, following
//	                  links up to HORIZON (instant, days, years, centuries,
//	                  geologic; default years)
//	erd loops         feedback loops and whether they reinforce or balance
//	erd lineage       historical cause-and-effect claims and how they hold today
//	erd export DIR    write every collection as a JSON Lines file into DIR
//	                  (loads into MongoDB, CouchDB, PostgreSQL jsonb, DuckDB...)
//	erd export-csv DIR
//	                  write every SQL table in db/schema.sql as a CSV file
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	erd "github.com/cmcmillan1/ai-claude-earth"
)

func main() {
	m, err := erd.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	args := os.Args[1:]
	switch {
	case len(args) == 0:
		for _, e := range m.Catalog.Entities {
			fmt.Printf("%-18s %2d domains, neighbors: %v\n", e.Name, len(e.Domains), m.Neighbors(e.ID))
		}
		fmt.Printf("\n%d entities, %d boundaries\n", len(m.Catalog.Entities), len(m.Boundaries))
	case args[0] == "json":
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(m); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	case args[0] == "path" && len(args) == 3:
		route, err := m.Path(args[1], args[2])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		for _, b := range route {
			fmt.Printf("%s -> %s via %s\n", b.From, b.To, b.Boundary.Name)
		}
	case args[0] == "events":
		for _, e := range m.Causality.Events {
			fmt.Printf("%-18s %s (%s goes %s)\n", e.ID, e.Name, e.Starts, e.Change)
		}
	case args[0] == "trace" && (len(args) == 2 || len(args) == 3):
		horizon := erd.Years
		if len(args) == 3 {
			if horizon, err = erd.ParseTimescale(args[2]); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(2)
			}
		}
		steps, err := m.Trace(args[1], horizon)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		for _, s := range steps {
			indent := strings.Repeat("  ", s.Depth-1)
			fmt.Printf("%s%s -> %s goes %s", indent, s.Link.Cause.Quantity, s.Link.Effect, s.Change)
			if s.Link.Via != "" {
				fmt.Printf(" [via %s]", s.Link.Via)
			}
			if s.Link.Threshold != "" {
				fmt.Printf(" (if %s)", s.Link.Threshold)
			}
			if s.Loop {
				fmt.Print(" <- feeds back on itself")
			}
			if s.Merges {
				fmt.Print(" <- also reached another way")
			}
			fmt.Println()
		}
	case args[0] == "loops":
		for _, l := range m.Causality.Loops {
			fmt.Printf("%s: %s\n  %s\n", l.Name, m.Causality.Kind(l), l.Note)
		}
	case args[0] == "lineage":
		for _, c := range m.Causality.Claims {
			fmt.Printf("%q\n  from: %s\n  today: %s: %s\n\n", c.Statement, c.Origin, c.Verdict, c.Today)
		}
	case args[0] == "export" && len(args) == 2:
		if err := m.ExportJSON(args[1]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		for _, c := range m.Collections() {
			fmt.Printf("%-20s %4d documents\n", c.Name+".jsonl", len(c.Docs))
		}
	case args[0] == "export-csv" && len(args) == 2:
		if err := m.ExportCSV(args[1]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		for _, t := range m.Tables() {
			fmt.Printf("%-20s %4d rows\n", t.Name+".csv", len(t.Rows))
		}
	default:
		fmt.Fprintln(os.Stderr, "usage: erd [json | path FROM TO | events | trace EVENT [HORIZON] | loops | lineage | export DIR | export-csv DIR]")
		os.Exit(2)
	}
}
