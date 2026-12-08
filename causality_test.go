package erd

import "testing"

func traceEffects(t *testing.T, m *Model, event string, h Timescale) map[string]TraceStep {
	t.Helper()
	steps, err := m.Trace(event, h)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]TraceStep{}
	for _, s := range steps {
		out[s.Link.ID] = s
	}
	return out
}

func TestRainLowersOceanSalinityAndCausesErosion(t *testing.T) {
	m := mustLoad(t)
	got := traceEffects(t, m, "rainfall", Years)
	for id, want := range map[string]Change{
		"rain-erosion":          Up,
		"rain-ocean-salinity":   Down,
		"runoff-ocean-salinity": Down,
		"sediment-coast":        Up,
	} {
		s, ok := got[id]
		if !ok {
			t.Errorf("rainfall trace missing %s", id)
			continue
		}
		if s.Change != want {
			t.Errorf("%s went %s, want %s", id, s.Change, want)
		}
	}
	if !got["runoff-ocean-salinity"].Merges {
		t.Error("salinity is reached by rain directly and via runoff; second route should be marked as merging")
	}
	if _, ok := got["rain-weathering"]; ok {
		t.Error("geologic-time weathering should be outside a years horizon")
	}
	if _, ok := traceEffects(t, m, "rainfall", Geologic)["rain-weathering"]; !ok {
		t.Error("geologic horizon should include weathering")
	}
}

func TestLightningChargesTheGround(t *testing.T) {
	m := mustLoad(t)
	s, ok := traceEffects(t, m, "lightning-strike", Instant)["lightning-ground-charge"]
	if !ok || s.Change != Up || s.Link.Via != "land-surface" {
		t.Errorf("lightning-ground-charge step = %+v, %v", s, ok)
	}
}

func TestPolarityCarriesThroughChains(t *testing.T) {
	m := mustLoad(t)
	got := traceEffects(t, m, "volcanic-eruption", Years)
	if got["aerosols-temperature"].Change != Down {
		t.Error("eruption should cool the surface")
	}
	if got["temperature-rain"].Change != Down {
		t.Error("cooling should reduce rainfall downstream")
	}
}

func TestTraceMarksFeedback(t *testing.T) {
	m := mustLoad(t)
	s, ok := traceEffects(t, m, "ice-melt", Centuries)["temperature-ice"]
	if !ok || !s.Loop || s.Change != Down {
		t.Errorf("ice melt should feed back on itself through warming: %+v", s)
	}
	if _, err := m.Trace("no-such-event", Years); err == nil {
		t.Error("expected unknown event error")
	}
}

func TestLoopKinds(t *testing.T) {
	m := mustLoad(t)
	want := map[string]LoopKind{"ice-albedo-feedback": Reinforcing, "weathering-thermostat": Balancing}
	for _, l := range m.Causality.Loops {
		if k := m.Causality.Kind(l); k != want[l.ID] {
			t.Errorf("%s is %s, want %s", l.ID, k, want[l.ID])
		}
	}
}

func TestCausalityValidation(t *testing.T) {
	m := mustLoad(t)
	cases := map[string]func(c *Causality){
		"bad effect domain": func(c *Causality) { c.Links[0].Effect.Domain = "nope" },
		"bad boundary":      func(c *Causality) { c.Links[0].Via = "nope" },
		"far boundary":      func(c *Causality) { c.Links[0].Via = "moho" },
		"bad polarity":      func(c *Causality) { c.Links[0].Polarity = "sideways" },
		"broken loop":       func(c *Causality) { c.Loops[0].Links = []string{"rain-runoff", "erosion-sediment"} },
		"claim bad link":    func(c *Causality) { c.Claims[0].Links = []string{"nope"} },
		"duplicate link":    func(c *Causality) { c.Links = append(c.Links, c.Links[0]) },
	}
	for name, mutate := range cases {
		bad := *m
		bad.Causality = DefaultCausality()
		mutate(&bad.Causality)
		if err := bad.Validate(); err == nil {
			t.Errorf("%s: expected validation error", name)
		}
	}
}

func TestLineageHasVerdicts(t *testing.T) {
	m := mustLoad(t)
	valid := map[Verdict]bool{Holds: true, Refined: true, Overturned: true, Debated: true, Untested: true}
	if len(m.Causality.Claims) == 0 {
		t.Fatal("no lineage claims")
	}
	for _, c := range m.Causality.Claims {
		if !valid[c.Verdict] || c.Origin == "" || c.Today == "" {
			t.Errorf("claim %s incomplete: %+v", c.ID, c)
		}
	}
}

func TestParseTimescale(t *testing.T) {
	if ts, err := ParseTimescale("centuries"); err != nil || ts != Centuries {
		t.Errorf("got %v, %v", ts, err)
	}
	if _, err := ParseTimescale("eons"); err == nil {
		t.Error("expected error")
	}
}
