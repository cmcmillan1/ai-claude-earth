package erd

import "fmt"

// UnitScale says how a unit's numbers behave.
type UnitScale string

const (
	Linear  UnitScale = "linear"  // converts to SI with a factor and offset
	Log10   UnitScale = "log10"   // decibels, magnitudes, pH
	Log2    UnitScale = "log2"    // octaves
	Ordinal UnitScale = "ordinal" // ranked categories such as the Beaufort scale
)

// ToSI converts a value in this unit to its SI unit: si = value*Factor + Offset.
type ToSI struct {
	Factor float64 `json:"factor"`
	Offset float64 `json:"offset,omitempty"`
}

// Unit is one unit of measure.
type Unit struct {
	ID       string    `json:"_id"`
	Symbol   string    `json:"symbol"`
	Name     string    `json:"name"`
	Kind     string    `json:"kind"`   // what it measures, e.g. "pressure"
	System   string    `json:"system"` // si-base, si-derived, si-prefixed, accepted, cgs, imperial, domain
	SIUnit   string    `json:"siUnit"` // _id of the coherent SI unit it converts to
	ToSI     *ToSI     `json:"toSI,omitempty"`
	Scale    UnitScale `json:"scale"`
	Entities []string  `json:"entities"` // Erd entities where it is common
	Aliases  []string  `json:"aliases"`
	Note     string    `json:"note,omitempty"`
}

// ValidateUnits checks that every unit's SI unit exists, IDs are unique, and
// linear units carry a conversion.
func ValidateUnits(units []Unit, c *Catalog) error {
	byID := map[string]Unit{}
	for _, u := range units {
		if _, dup := byID[u.ID]; dup {
			return fmt.Errorf("duplicate unit %q", u.ID)
		}
		byID[u.ID] = u
	}
	for _, u := range units {
		si, ok := byID[u.SIUnit]
		if !ok {
			return fmt.Errorf("unit %q: unknown SI unit %q", u.ID, u.SIUnit)
		}
		if si.SIUnit != si.ID {
			return fmt.Errorf("unit %q: SI unit %q is not itself coherent SI", u.ID, u.SIUnit)
		}
		if u.Scale == Linear && (u.ToSI == nil || u.ToSI.Factor == 0) {
			return fmt.Errorf("unit %q: linear unit needs a toSI factor", u.ID)
		}
		if u.Scale != Linear && u.ToSI != nil {
			return fmt.Errorf("unit %q: %s units have no linear conversion", u.ID, u.Scale)
		}
		for _, e := range u.Entities {
			if _, ok := c.Entity(e); !ok {
				return fmt.Errorf("unit %q: unknown entity %q", u.ID, e)
			}
		}
	}
	return nil
}
