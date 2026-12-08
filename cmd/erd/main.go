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
//	erd lore          historical cause-and-effect beliefs and how they hold today
//	erd export DIR [SOURCE]
//	                  write every collection as a JSON Lines file into DIR,
//	                  recording what changed since the last export in
//	                  provenance.jsonl; SOURCE defaults to the git commit
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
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
	case args[0] == "lore" || args[0] == "lineage":
		for _, c := range m.Causality.Lore {
			fmt.Printf("%q\n  from: %s\n  today: %s: %s\n\n", c.Statement, c.Origin, c.Verdict, c.Today)
		}
	case args[0] == "export" && (len(args) == 2 || len(args) == 3):
		src := gitSource()
		if len(args) == 3 {
			src = args[2]
		}
		st, err := m.ExportJSON(args[1], erd.ExportOptions{Source: src})
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Printf("batch %s from %s: %d inserted, %d updated, %d deleted, %d unchanged\n",
			st.Batch, src, st.Inserted, st.Updated, st.Deleted, st.Unchanged)
	default:
		fmt.Fprintln(os.Stderr, "usage: erd [json | path FROM TO | events | trace EVENT [HORIZON] | loops | lore | export DIR [SOURCE]]")
		os.Exit(2)
	}
}

// gitSource names the current git commit, marking uncommitted changes.
func gitSource() string {
	out, err := exec.Command("git", "rev-parse", "--short", "HEAD").Output()
	if err != nil {
		return "unknown"
	}
	src := "git:" + strings.TrimSpace(string(out))
	if dirty, _ := exec.Command("git", "status", "--porcelain").Output(); len(dirty) > 0 {
		src += "+uncommitted"
	}
	return src
}
