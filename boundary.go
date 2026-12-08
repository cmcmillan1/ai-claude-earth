package erd

import (
	"fmt"
	"sort"
)

// Kind separates physical surfaces from looser process links.
type Kind string

const (
	// Physical boundaries are real surfaces or layers where two entities meet.
	Physical Kind = "physical"
	// Coupling links entities that affect each other without sharing a surface,
	// such as Climate and Weather.
	Coupling Kind = "coupling"
)

// FluxKind is what crosses a boundary.
type FluxKind string

const (
	Heat      FluxKind = "heat"
	Water     FluxKind = "water"
	Matter    FluxKind = "matter"
	Gas       FluxKind = "gas"
	Momentum  FluxKind = "momentum"
	Charge    FluxKind = "charge"
	Magnetic  FluxKind = "magnetic"
	Radiation FluxKind = "radiation"
	Info      FluxKind = "information"
)

// Direction of a flux relative to a boundary's A and B sides.
type Direction string

const (
	AToB Direction = "a-to-b"
	BToA Direction = "b-to-a"
	Both Direction = "both"
)

// Flux is one thing that moves across a boundary.
type Flux struct {
	Kind      FluxKind  `json:"kind"`
	Direction Direction `json:"direction"`
	Note      string    `json:"note,omitempty"`
}

// Sharpness says how abruptly properties change across a boundary.
type Sharpness string

const (
	Sharp   Sharpness = "sharp"
	Gradual Sharpness = "gradual"
)

// Endpoint is one side of a boundary: an entity, optionally narrowed to a domain.
type Endpoint struct {
	Entity string `json:"entity"`
	Domain string `json:"domain,omitempty"`
}

// Boundary is where two entities meet. Its fields are the "shared properties"
// domain of Transition zones: gradients, sharpness, movement and fluxes.
type Boundary struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Kind      Kind      `json:"kind"`
	A         Endpoint  `json:"a"`
	B         Endpoint  `json:"b"`
	Zone      string    `json:"zone,omitempty"` // domain ID within the transition-zones entity
	Gradients []string  `json:"gradients,omitempty"`
	Sharpness Sharpness `json:"sharpness,omitempty"`
	Moves     bool      `json:"moves"`
	Fluxes    []Flux    `json:"fluxes"`
}

// Other returns the entity on the far side of the boundary from id.
func (b Boundary) Other(id string) (string, bool) {
	switch id {
	case b.A.Entity:
		return b.B.Entity, true
	case b.B.Entity:
		return b.A.Entity, true
	}
	return "", false
}

// Touches reports whether the boundary has id on either side.
func (b Boundary) Touches(id string) bool {
	_, ok := b.Other(id)
	return ok
}

// Model is the full Erd model: entities plus the boundaries between them.
type Model struct {
	Catalog    *Catalog   `json:"catalog"`
	Boundaries []Boundary `json:"boundaries"`
	Causality  Causality  `json:"causality"`
}

// Load parses the embedded domain map and attaches the default boundaries.
func Load() (*Model, error) {
	c, err := LoadCatalog()
	if err != nil {
		return nil, err
	}
	m := &Model{Catalog: c, Boundaries: DefaultBoundaries(), Causality: DefaultCausality()}
	if err := m.Validate(); err != nil {
		return nil, err
	}
	return m, nil
}

// Validate checks that every boundary, link, event, loop and lore entry points at
// things that exist in the catalog.
func (m *Model) Validate() error {
	zones, ok := m.Catalog.Entity("transition-zones")
	if !ok {
		return fmt.Errorf("catalog has no transition-zones entity")
	}
	seen := map[string]bool{}
	for _, b := range m.Boundaries {
		if seen[b.ID] {
			return fmt.Errorf("duplicate boundary %q", b.ID)
		}
		seen[b.ID] = true
		for _, ep := range []Endpoint{b.A, b.B} {
			e, ok := m.Catalog.Entity(ep.Entity)
			if !ok {
				return fmt.Errorf("boundary %q: unknown entity %q", b.ID, ep.Entity)
			}
			if ep.Domain != "" {
				if _, ok := e.Domain(ep.Domain); !ok {
					return fmt.Errorf("boundary %q: entity %q has no domain %q", b.ID, ep.Entity, ep.Domain)
				}
			}
		}
		if b.Zone != "" {
			if _, ok := zones.Domain(b.Zone); !ok {
				return fmt.Errorf("boundary %q: unknown transition zone %q", b.ID, b.Zone)
			}
		}
		if b.Kind != Physical && b.Kind != Coupling {
			return fmt.Errorf("boundary %q: unknown kind %q", b.ID, b.Kind)
		}
	}
	if err := m.validateCausality(); err != nil {
		return err
	}
	if err := ValidateUnits(DefaultUnits(), m.Catalog); err != nil {
		return err
	}
	return ValidateSpectrum(DefaultSpectrum(), m.Catalog)
}

// BoundariesOf returns every boundary touching the entity.
func (m *Model) BoundariesOf(id string) []Boundary {
	var out []Boundary
	for _, b := range m.Boundaries {
		if b.Touches(id) {
			out = append(out, b)
		}
	}
	return out
}

// Between returns the boundaries that directly join entities a and b.
func (m *Model) Between(a, b string) []Boundary {
	var out []Boundary
	for _, bd := range m.Boundaries {
		if o, ok := bd.Other(a); ok && o == b {
			out = append(out, bd)
		}
	}
	return out
}

// Neighbors returns the other entities that share a boundary with id, sorted.
// Internal boundaries (an entity meeting itself) are left out.
func (m *Model) Neighbors(id string) []string {
	set := map[string]bool{}
	for _, b := range m.Boundaries {
		if o, ok := b.Other(id); ok && o != id {
			set[o] = true
		}
	}
	out := make([]string, 0, len(set))
	for n := range set {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

// Step is one hop of a path: crossing Boundary from one entity to the next.
type Step struct {
	From     string   `json:"from"`
	To       string   `json:"to"`
	Boundary Boundary `json:"boundary"`
}

// Path finds the fewest boundary crossings from entity a to entity b, for
// example how heat from the core reaches the atmosphere.
func (m *Model) Path(a, b string) ([]Step, error) {
	for _, id := range []string{a, b} {
		if _, ok := m.Catalog.Entity(id); !ok {
			return nil, fmt.Errorf("unknown entity %q", id)
		}
	}
	if a == b {
		return nil, nil
	}
	prev := map[string]Step{a: {}}
	queue := []string{a}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for _, bd := range m.Boundaries {
			next, ok := bd.Other(cur)
			if !ok || next == cur {
				continue
			}
			if _, seen := prev[next]; seen {
				continue
			}
			prev[next] = Step{From: cur, To: next, Boundary: bd}
			if next == b {
				var route []Step
				for at := b; at != a; at = prev[at].From {
					route = append([]Step{prev[at]}, route...)
				}
				return route, nil
			}
			queue = append(queue, next)
		}
	}
	return nil, fmt.Errorf("no path from %q to %q", a, b)
}
