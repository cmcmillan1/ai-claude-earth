package erd

// DefaultBoundaries is Erd's starting set of boundaries, built from the
// Transition zones entity. Physical ones are real surfaces; couplings join
// entities that influence each other without a shared surface.
func DefaultBoundaries() []Boundary {
	return []Boundary{
		// Deep Earth.
		{
			ID: "core-mantle-boundary", Name: "Core–mantle boundary (D″)", Kind: Physical,
			A: Endpoint{"core", "heat-budget"}, B: Endpoint{"mantle", "magnetism-and-core-coupling"},
			Zone: "core-mantle", Sharpness: Sharp,
			Gradients: []string{"temperature", "density", "composition", "viscosity"},
			Fluxes: []Flux{
				{Heat, AToB, "core cooling drives the geodynamo"},
				{Momentum, Both, "electromagnetic, gravitational and viscous coupling; length-of-day changes"},
				{Magnetic, AToB, "field filtered by lower-mantle conductivity"},
				{Matter, Both, "chemical exchange; possible plume origin"},
			},
		},
		{
			ID: "inner-core-boundary", Name: "Inner–outer core boundary", Kind: Physical,
			A: Endpoint{"core", "inner-core-growth"}, B: Endpoint{"core", "geodynamo"},
			Zone: "inner-outer-core", Sharpness: Sharp, Moves: true,
			Gradients: []string{"phase", "density", "light-element content"},
			Fluxes:    []Flux{{Heat, AToB, "latent heat of freezing"}, {Matter, AToB, "light elements released as the inner core grows"}},
		},
		{
			ID: "mantle-transition-zone", Name: "Mantle transition zone (410–660 km)", Kind: Physical,
			A: Endpoint{"mantle", "divisions"}, B: Endpoint{"mantle", "subducted-slabs"},
			Zone: "mantle-transition-zone", Sharpness: Gradual,
			Gradients: []string{"mineral phase", "density", "seismic velocity", "water content"},
			Fluxes:    []Flux{{Matter, Both, "slabs sinking, plumes rising"}, {Water, Both, "water stored in transition-zone minerals"}},
		},
		{
			ID: "moho", Name: "Moho", Kind: Physical,
			A: Endpoint{"crust", "lower-boundary"}, B: Endpoint{"mantle", "divisions"},
			Zone: "crust-mantle", Sharpness: Sharp,
			Gradients: []string{"density", "seismic velocity", "composition"},
			Fluxes:    []Flux{{Heat, BToA, ""}, {Matter, Both, "subduction down, melts up"}},
		},

		// Surface.
		{
			ID: "bedrock-surface", Name: "Bedrock surface", Kind: Physical,
			A: Endpoint{"terrain", "landform-origins"}, B: Endpoint{"crust", "structure-and-thickness"},
			Sharpness: Gradual, Moves: true,
			Gradients: []string{"weathering", "soil depth"},
			Fluxes:    []Flux{{Matter, Both, "uplift raises terrain, erosion strips it"}},
		},
		{
			ID: "groundwater-table", Name: "Groundwater and aquifers", Kind: Physical,
			A: Endpoint{"watersheds", "groundwater"}, B: Endpoint{"crust", "composition"},
			Sharpness: Gradual, Moves: true,
			Gradients: []string{"saturation", "pressure", "temperature"},
			Fluxes:    []Flux{{Water, Both, "recharge and discharge"}, {Matter, AToB, "dissolution"}},
		},
		{
			ID: "coastline", Name: "Coastline", Kind: Physical,
			A: Endpoint{"terrain", "landforms"}, B: Endpoint{"oceans", "structure-and-zones"},
			Zone: "land-ocean", Sharpness: Gradual, Moves: true,
			Gradients: []string{"elevation", "wave energy"},
			Fluxes:    []Flux{{Matter, Both, "erosion and deposition"}, {Water, BToA, "storm surge, tides"}},
		},
		{
			ID: "estuary", Name: "Estuary", Kind: Physical,
			A: Endpoint{"watersheds", "water-properties-and-state"}, B: Endpoint{"oceans", "physical-properties"},
			Zone: "land-ocean", Sharpness: Gradual, Moves: true,
			Gradients: []string{"salinity", "temperature", "density"},
			Fluxes:    []Flux{{Water, AToB, "river outflow"}, {Matter, AToB, "sediment and nutrients"}, {Water, BToA, "tidal salt-water intrusion"}},
		},
		{
			ID: "ice-ocean", Name: "Ice shelves and grounding lines", Kind: Physical,
			A: Endpoint{"crust", "ice-fields"}, B: Endpoint{"oceans", "water-state-and-ice"},
			Zone: "ice-boundaries", Sharpness: Sharp, Moves: true,
			Gradients: []string{"phase", "temperature", "salinity"},
			Fluxes:    []Flux{{Water, AToB, "meltwater and icebergs"}, {Heat, BToA, "warm water melting ice from below"}},
		},

		// Air and space.
		{
			ID: "sea-surface", Name: "Sea surface", Kind: Physical,
			A: Endpoint{"oceans", "ocean-atmosphere-exchange"}, B: Endpoint{"atmosphere-layers", "troposphere"},
			Zone: "ocean-atmosphere", Sharpness: Sharp, Moves: true,
			Gradients: []string{"temperature", "humidity", "gas concentration"},
			Fluxes: []Flux{
				{Heat, Both, ""}, {Water, AToB, "evaporation"}, {Water, BToA, "rain"},
				{Gas, Both, "CO2 and O2 exchange"}, {Momentum, BToA, "wind drives waves and currents"},
			},
		},
		{
			ID: "land-surface", Name: "Land surface", Kind: Physical,
			A: Endpoint{"terrain", "surface-cover"}, B: Endpoint{"atmosphere-layers", "troposphere"},
			Zone: "land-atmosphere", Sharpness: Sharp,
			Gradients: []string{"temperature", "humidity", "wind speed"},
			Fluxes:    []Flux{{Heat, Both, ""}, {Water, Both, "evapotranspiration and precipitation"}, {Momentum, BToA, "surface drag"}},
		},
		{
			ID: "precipitation-runoff", Name: "Precipitation and runoff", Kind: Physical,
			A: Endpoint{"atmosphere-layers", "troposphere"}, B: Endpoint{"watersheds", "hydrologic-flow"},
			Sharpness: Gradual,
			Fluxes:    []Flux{{Water, AToB, "precipitation"}, {Water, BToA, "evaporation"}},
		},
		{
			ID: "thermosphere-ionosphere", Name: "Thermosphere–ionosphere", Kind: Physical,
			A: Endpoint{"atmosphere-layers", "thermosphere"}, B: Endpoint{"ionosphere", "regions"},
			Zone: "atmosphere-space", Sharpness: Gradual, Moves: true,
			Gradients: []string{"ionization", "electron density", "temperature"},
			Fluxes: []Flux{
				{Radiation, BToA, "solar UV and X-rays ionize the upper air"},
				{Charge, Both, "sprites, jets and the global electric circuit"},
				{Momentum, AToB, "atmospheric waves rising from below"},
			},
		},
		{
			ID: "magnetic-field-ionosphere", Name: "Magnetic field and ionosphere", Kind: Coupling,
			A: Endpoint{"core", "magnetic-field-behavior"}, B: Endpoint{"ionosphere", "auroras-and-polar-effects"},
			Fluxes: []Flux{{Magnetic, AToB, "the geodynamo's field shapes auroras and space weather"}},
		},

		// Couplings between process and lens entities.
		{ID: "weather-in-troposphere", Name: "Weather happens in the troposphere", Kind: Coupling,
			A: Endpoint{"weather", "state-variables"}, B: Endpoint{"atmosphere-layers", "troposphere"},
			Fluxes: []Flux{{Info, Both, ""}}},
		{ID: "climate-weather", Name: "Climate is weather averaged over time", Kind: Coupling,
			A: Endpoint{"climate", "projection-and-change"}, B: Endpoint{"weather", "observation-and-forecasting"},
			Fluxes: []Flux{{Info, BToA, "weather statistics build the climate record"}, {Info, AToB, "climate sets the odds for weather"}}},
		{ID: "climate-oceans", Name: "Ocean circulation and climate", Kind: Coupling,
			A: Endpoint{"climate", "circulation-and-oscillations"}, B: Endpoint{"oceans", "currents-and-circulation"},
			Fluxes: []Flux{{Heat, Both, "thermohaline circulation, ENSO"}}},
		{ID: "geology-crust", Name: "Geologic processes shape the crust", Kind: Coupling,
			A: Endpoint{"geology", "plate-tectonics"}, B: Endpoint{"crust", "formation-and-recycling"},
			Fluxes: []Flux{{Matter, Both, ""}}},
		{ID: "geology-mantle", Name: "Geophysics of the deep Earth", Kind: Coupling,
			A: Endpoint{"geology", "geophysics-and-gravitational-forces"}, B: Endpoint{"mantle", "mantle-convection"},
			Fluxes: []Flux{{Heat, Both, ""}}},
		{ID: "observer-perception", Name: "Observers perceive through senses and instruments", Kind: Coupling,
			A: Endpoint{"observer", "capabilities"}, B: Endpoint{"perception", "extended-senses"},
			Fluxes: []Flux{{Info, BToA, ""}}},
		{ID: "observer-timespan", Name: "Every observation has a moment", Kind: Coupling,
			A: Endpoint{"observer", "moment-of-observation"}, B: Endpoint{"timespan", "past-present-and-future"},
			Fluxes: []Flux{{Info, Both, ""}}},
		{ID: "observer-terrain", Name: "Vantage point on the surface", Kind: Coupling,
			A: Endpoint{"observer", "position-and-vantage"}, B: Endpoint{"terrain", "mapping-and-data"},
			Fluxes: []Flux{{Info, BToA, ""}}},
	}
}
