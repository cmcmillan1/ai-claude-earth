package erd

import (
	"fmt"
	"strings"
)

// Ref names a measurable quantity inside an entity's domain, such as
// oceans / physical-properties / "surface salinity". Links chain together
// when one link's effect is exactly another link's cause.
type Ref struct {
	Entity   string `json:"entity"`
	Domain   string `json:"domain"`
	Quantity string `json:"quantity"`
}

func (r Ref) String() string { return r.Entity + "/" + r.Domain + ": " + r.Quantity }

// Polarity says whether an effect moves the same way as its cause or the
// opposite way, as in a causal loop diagram.
type Polarity string

const (
	Same     Polarity = "same"
	Opposite Polarity = "opposite"
)

// Change is the direction a quantity moves.
type Change int

const (
	Down Change = -1
	Up   Change = 1
)

// MarshalText writes the change as "up" or "down" in JSON.
func (c Change) MarshalText() ([]byte, error) { return []byte(c.String()), nil }

func (c Change) String() string {
	if c == Up {
		return "up"
	}
	return "down"
}

// Apply returns the effect's change given the cause's change.
func (p Polarity) Apply(c Change) Change {
	if p == Opposite {
		return -c
	}
	return c
}

// Strength is a rough size for a link.
type Strength string

const (
	Weak     Strength = "weak"
	Moderate Strength = "moderate"
	Strong   Strength = "strong"
)

// Timescale is roughly how long a link takes to play out. Traces use it as a
// horizon so a rainstorm doesn't run on into geologic-time effects.
type Timescale int

const (
	Instant   Timescale = iota // seconds to an hour
	Days                       // hours to weeks
	Years                      // months to a few years
	Centuries                  // decades to centuries
	Geologic                   // thousands of years and more
)

var timescaleNames = []string{"instant", "days", "years", "centuries", "geologic"}

func (t Timescale) String() string {
	if t < 0 || int(t) >= len(timescaleNames) {
		return fmt.Sprintf("timescale(%d)", int(t))
	}
	return timescaleNames[t]
}

// MarshalText writes the timescale by name in JSON.
func (t Timescale) MarshalText() ([]byte, error) { return []byte(t.String()), nil }

// ParseTimescale reads a timescale name such as "years".
func ParseTimescale(s string) (Timescale, error) {
	for i, n := range timescaleNames {
		if n == s {
			return Timescale(i), nil
		}
	}
	return 0, fmt.Errorf("unknown timescale %q (want one of %s)", s, strings.Join(timescaleNames, ", "))
}

// Link is one cause leading to one effect.
type Link struct {
	ID        string    `json:"id"`
	Cause     Ref       `json:"cause"`
	Effect    Ref       `json:"effect"`
	Polarity  Polarity  `json:"polarity"`
	Strength  Strength  `json:"strength"`
	Timescale Timescale `json:"timescale"`
	Via       string    `json:"via,omitempty"`       // boundary ID the effect travels through
	Threshold string    `json:"threshold,omitempty"` // when the effect only starts past a level
	Lag       string    `json:"lag,omitempty"`
	Duration  string    `json:"duration,omitempty"`
	Status    Status    `json:"status"`
	Detection string    `json:"detection,omitempty"`
	Note      string    `json:"note,omitempty"`
}

// Event is something that happens and starts a trace.
type Event struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Starts Ref    `json:"starts"`
	Change Change `json:"change"`
}

// LoopKind classifies a feedback loop.
type LoopKind string

const (
	Reinforcing LoopKind = "reinforcing"
	Balancing   LoopKind = "balancing"
)

// Loop is a chain of links that returns to where it started.
type Loop struct {
	ID    string   `json:"id"`
	Name  string   `json:"name"`
	Links []string `json:"links"`
	Note  string   `json:"note,omitempty"`
}

// Verdict is how a piece of lore stands today.
type Verdict string

const (
	Holds     Verdict = "holds"
	Refined   Verdict = "refined"
	Disproven Verdict = "overturned"
	Debated   Verdict = "debated"
	Untested  Verdict = "untested"
)

// Lore is a cause-and-effect belief from history (a saying, tradition or
// early scientific idea), traced to how it holds today.
type Lore struct {
	ID        string `json:"id"`
	Statement string `json:"statement"`
	Origin    string `json:"origin"` // who, where and when
	// OriginYear places the belief on a timeline; negative is BC, 0 is unknown.
	OriginYear int      `json:"originYear,omitempty"`
	Perceived  string   `json:"perceived"` // how people came to notice it
	Verdict    Verdict  `json:"verdict"`
	Today      string   `json:"today"`
	Links      []string `json:"links,omitempty"` // modern links that carry the idea
}

// Causality is the Cause and effect entity's data.
type Causality struct {
	Events []Event `json:"events"`
	Links  []Link  `json:"links"`
	Loops  []Loop  `json:"loops"`
	Lore   []Lore  `json:"lore"`
	// Units gives each quantity (by QuantityKey) its standard unit ID.
	Units map[string]string `json:"units"`
}

// Refs lists every quantity used by events and links, without repeats, in
// first-use order.
func (c *Causality) Refs() []Ref {
	seen := map[Ref]bool{}
	var out []Ref
	add := func(r Ref) {
		if !seen[r] {
			seen[r] = true
			out = append(out, r)
		}
	}
	for _, e := range c.Events {
		add(e.Starts)
	}
	for _, l := range c.Links {
		add(l.Cause)
		add(l.Effect)
	}
	return out
}

func (c *Causality) link(id string) (Link, bool) {
	for _, l := range c.Links {
		if l.ID == id {
			return l, true
		}
	}
	return Link{}, false
}

// Kind works out whether a loop reinforces or balances itself: an even number
// of opposite links reinforces, an odd number balances.
func (c *Causality) Kind(l Loop) LoopKind {
	opp := 0
	for _, id := range l.Links {
		if lk, _ := c.link(id); lk.Polarity == Opposite {
			opp++
		}
	}
	if opp%2 == 0 {
		return Reinforcing
	}
	return Balancing
}

func (m *Model) validateRef(where string, r Ref) error {
	e, ok := m.Catalog.Entity(r.Entity)
	if !ok {
		return fmt.Errorf("%s: unknown entity %q", where, r.Entity)
	}
	if _, ok := e.Domain(r.Domain); !ok {
		return fmt.Errorf("%s: entity %q has no domain %q", where, r.Entity, r.Domain)
	}
	if strings.TrimSpace(r.Quantity) == "" {
		return fmt.Errorf("%s: missing quantity", where)
	}
	return nil
}

func (m *Model) validateCausality() error {
	c := m.Causality
	boundaries := map[string]Boundary{}
	for _, b := range m.Boundaries {
		boundaries[b.ID] = b
	}
	ids := map[string]bool{}
	for _, l := range c.Links {
		if ids[l.ID] {
			return fmt.Errorf("duplicate link %q", l.ID)
		}
		ids[l.ID] = true
		if err := m.validateRef("link "+l.ID+" cause", l.Cause); err != nil {
			return err
		}
		if err := m.validateRef("link "+l.ID+" effect", l.Effect); err != nil {
			return err
		}
		if l.Polarity != Same && l.Polarity != Opposite {
			return fmt.Errorf("link %q: bad polarity %q", l.ID, l.Polarity)
		}
		if l.Via != "" {
			b, ok := boundaries[l.Via]
			if !ok {
				return fmt.Errorf("link %q: unknown boundary %q", l.ID, l.Via)
			}
			if !b.Touches(l.Cause.Entity) && !b.Touches(l.Effect.Entity) {
				return fmt.Errorf("link %q: boundary %q touches neither end", l.ID, l.Via)
			}
		}
	}
	for _, e := range c.Events {
		if err := m.validateRef("event "+e.ID, e.Starts); err != nil {
			return err
		}
		if e.Change != Up && e.Change != Down {
			return fmt.Errorf("event %q: change must be up or down", e.ID)
		}
	}
	for _, lp := range c.Loops {
		if len(lp.Links) == 0 {
			return fmt.Errorf("loop %q has no links", lp.ID)
		}
		for i, id := range lp.Links {
			cur, ok := c.link(id)
			if !ok {
				return fmt.Errorf("loop %q: unknown link %q", lp.ID, id)
			}
			next, _ := c.link(lp.Links[(i+1)%len(lp.Links)])
			if cur.Effect != next.Cause {
				return fmt.Errorf("loop %q: link %q does not lead into %q", lp.ID, id, next.ID)
			}
		}
	}
	units := map[string]bool{}
	for _, u := range DefaultUnits() {
		units[u.ID] = true
	}
	for _, r := range c.Refs() {
		u, ok := c.Units[QuantityKey(r)]
		if !ok {
			return fmt.Errorf("quantity %q has no unit", QuantityKey(r))
		}
		if !units[u] {
			return fmt.Errorf("quantity %q: unknown unit %q", QuantityKey(r), u)
		}
	}
	for _, cl := range c.Lore {
		for _, id := range cl.Links {
			if _, ok := c.link(id); !ok {
				return fmt.Errorf("lore %q: unknown link %q", cl.ID, id)
			}
		}
	}
	return nil
}

// TraceStep is one effect reached while tracing an event.
type TraceStep struct {
	Depth  int    `json:"depth"`
	Link   Link   `json:"link"`
	Change Change `json:"change"` // direction the effect moves
	// Loop is set when the effect is already upstream in this same chain:
	// the event feeds back on itself.
	Loop bool `json:"loop,omitempty"`
	// Merges is set when another chain already reached the effect, so two
	// routes converge on it.
	Merges bool `json:"merges,omitempty"`
}

// Trace follows an event through every link it sets off, breadth first, and
// reports which way each effect moves. Polarity is carried along the chain,
// so a cooling eruption shows up as less rain downstream. Only links that
// play out within the horizon are followed.
func (m *Model) Trace(eventID string, horizon Timescale) ([]TraceStep, error) {
	var ev *Event
	for i := range m.Causality.Events {
		if m.Causality.Events[i].ID == eventID {
			ev = &m.Causality.Events[i]
		}
	}
	if ev == nil {
		return nil, fmt.Errorf("unknown event %q", eventID)
	}
	type node struct {
		ref      Ref
		change   Change
		depth    int
		upstream map[Ref]bool
	}
	reached := map[Ref]bool{ev.Starts: true}
	queue := []node{{ev.Starts, ev.Change, 0, map[Ref]bool{ev.Starts: true}}}
	var steps []TraceStep
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for _, l := range m.Causality.Links {
			if l.Cause != cur.ref || l.Timescale > horizon {
				continue
			}
			st := TraceStep{Depth: cur.depth + 1, Link: l, Change: l.Polarity.Apply(cur.change)}
			switch {
			case cur.upstream[l.Effect]:
				st.Loop = true
			case reached[l.Effect]:
				st.Merges = true
			default:
				reached[l.Effect] = true
				up := map[Ref]bool{l.Effect: true}
				for r := range cur.upstream {
					up[r] = true
				}
				queue = append(queue, node{l.Effect, st.Change, st.Depth, up})
			}
			steps = append(steps, st)
		}
	}
	return steps, nil
}
