package erd

import "fmt"

// Scale is one of the grand observer's nested levels.
type Scale int

const (
	Galaxy Scale = iota
	SolarSystem
	Earth
)

func (s Scale) String() string {
	switch s {
	case Galaxy:
		return "galaxy"
	case SolarSystem:
		return "solar system"
	case Earth:
		return "earth"
	}
	return fmt.Sprintf("scale(%d)", int(s))
}

func (s Scale) valid() bool { return s >= Galaxy && s <= Earth }

// GrandObserver is the theoretical observer from the Observer entity. It sees
// the galaxy, the solar system and Earth as three nested entities and can
// "tunnel" only into an adjacent level: never skip a level or leave the stack.
type GrandObserver struct {
	level Scale
}

// NewGrandObserver starts an observer at the given level.
func NewGrandObserver(at Scale) (*GrandObserver, error) {
	if !at.valid() {
		return nil, fmt.Errorf("unknown scale %v", at)
	}
	return &GrandObserver{level: at}, nil
}

// Level is where the observer is now.
func (g *GrandObserver) Level() Scale { return g.level }

// CanTunnel reports whether the observer may move to the target level.
func (g *GrandObserver) CanTunnel(to Scale) bool {
	d := int(to) - int(g.level)
	return to.valid() && (d == 1 || d == -1)
}

// Tunnel moves the observer one level in or out.
func (g *GrandObserver) Tunnel(to Scale) error {
	if !g.CanTunnel(to) {
		return fmt.Errorf("cannot tunnel from %v to %v: only adjacent levels are reachable", g.level, to)
	}
	g.level = to
	return nil
}
