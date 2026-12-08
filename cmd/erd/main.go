// Command erd prints Erd's entity model, or exports it as JSON for a client.
//
//	erd               summary of entities and boundaries
//	erd json          full model as JSON
//	erd path A B      boundaries crossed travelling from entity A to entity B
package main

import (
	"encoding/json"
	"fmt"
	"os"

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
	default:
		fmt.Fprintln(os.Stderr, "usage: erd [json | path FROM TO]")
		os.Exit(2)
	}
}
