package erd

import "fmt"

// Range is a minimum and maximum. Bands are stored by frequency; wavelength
// and photon energy are derived from it.
type Range struct {
	Min float64 `json:"min"`
	Max float64 `json:"max"`
}

// SpectrumBand is a named range of the electromagnetic, acoustic or seismic
// spectrum.
type SpectrumBand struct {
	ID          string   `json:"_id"`
	Name        string   `json:"name"`
	Spectrum    string   `json:"spectrum"` // electromagnetic, acoustic, seismic
	Parent      string   `json:"parent,omitempty"`
	FrequencyHz Range    `json:"frequencyHz"`
	WavelengthM *Range   `json:"wavelengthM,omitempty"` // electromagnetic only, in vacuum
	EnergyEV    *Range   `json:"energyEV,omitempty"`    // electromagnetic only, photon energy
	PeriodS     Range    `json:"periodS"`
	Penetration string   `json:"penetration,omitempty"`
	Uses        []string `json:"uses"`
	Entities    []string `json:"entities"`
	Status      Status   `json:"status"`
}

// FrequencyMinHz is exposed for indexing.
func (b SpectrumBand) FrequencyMinHz() float64 { return b.FrequencyHz.Min }

func band(id, name, spectrum, parent string, fmin, fmax float64, pen string, uses, ents []string) SpectrumBand {
	b := SpectrumBand{
		ID: id, Name: name, Spectrum: spectrum, Parent: parent,
		FrequencyHz: Range{fmin, fmax}, PeriodS: Range{1 / fmax, 1 / fmin},
		Penetration: pen, Uses: uses, Entities: ents, Status: Established,
	}
	if b.Uses == nil {
		b.Uses = []string{}
	}
	if b.Entities == nil {
		b.Entities = []string{}
	}
	if spectrum == "electromagnetic" {
		b.WavelengthM = &Range{c0 / fmax, c0 / fmin}
		b.EnergyEV = &Range{planck * fmin / eV, planck * fmax / eV}
	}
	return b
}

// fromWavelength converts a wavelength range in metres to a frequency range.
func fromWavelength(minM, maxM float64) (float64, float64) { return c0 / maxM, c0 / minM }

// ValidateSpectrum checks parents exist, ranges are sane, and every child sits
// inside its parent.
func ValidateSpectrum(bands []SpectrumBand, c *Catalog) error {
	byID := map[string]SpectrumBand{}
	for _, b := range bands {
		if _, dup := byID[b.ID]; dup {
			return fmt.Errorf("duplicate band %q", b.ID)
		}
		byID[b.ID] = b
	}
	for _, b := range bands {
		if !(b.FrequencyHz.Min > 0 && b.FrequencyHz.Min < b.FrequencyHz.Max) {
			return fmt.Errorf("band %q: bad frequency range %v", b.ID, b.FrequencyHz)
		}
		if b.Parent != "" {
			p, ok := byID[b.Parent]
			if !ok {
				return fmt.Errorf("band %q: unknown parent %q", b.ID, b.Parent)
			}
			if p.Spectrum != b.Spectrum {
				return fmt.Errorf("band %q: parent %q is in another spectrum", b.ID, b.Parent)
			}
			const tol = 1.0001
			if b.FrequencyHz.Min*tol < p.FrequencyHz.Min || b.FrequencyHz.Max > p.FrequencyHz.Max*tol {
				return fmt.Errorf("band %q lies outside parent %q", b.ID, b.Parent)
			}
		}
		for _, e := range b.Entities {
			if _, ok := c.Entity(e); !ok {
				return fmt.Errorf("band %q: unknown entity %q", b.ID, e)
			}
		}
	}
	return nil
}
