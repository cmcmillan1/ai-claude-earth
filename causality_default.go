package erd

// Quantities shared between links. Reusing the same Ref is what lets links
// chain into cascades and loops.
var (
	qRain        = Ref{"weather", "precipitation", "rainfall"}
	qSurfTemp    = Ref{"weather", "state-variables", "surface temperature"}
	qRunoff      = Ref{"watersheds", "hydrologic-flow", "runoff and streamflow"}
	qSediment    = Ref{"watersheds", "water-quality", "sediment load"}
	qErosion     = Ref{"terrain", "terrain-change", "erosion"}
	qLandslides  = Ref{"terrain", "terrain-change", "landslides"}
	qGroundQ     = Ref{"terrain", "surface-cover", "surface negative charge"}
	qWildfire    = Ref{"terrain", "surface-cover", "wildfire"}
	qOceanSal    = Ref{"oceans", "physical-properties", "surface salinity"}
	qCoastSed    = Ref{"oceans", "seafloor", "coastal sediment deposits"}
	qTsunami     = Ref{"oceans", "tides-and-waves", "tsunami"}
	qSeaLevel    = Ref{"oceans", "human-use-and-impact", "sea level"}
	qLightning   = Ref{"atmosphere-layers", "atmospheric-electricity", "lightning strikes"}
	qNOx         = Ref{"atmosphere-layers", "composition", "nitrogen oxides"}
	qSprites     = Ref{"ionosphere", "coupling-with-below", "sprites and elves"}
	qIonoDisturb = Ref{"ionosphere", "coupling-with-below", "ionospheric disturbance"}
	qGeoStorm    = Ref{"ionosphere", "space-weather", "geomagnetic storm"}
	qRadioErr    = Ref{"ionosphere", "radio-propagation", "GPS and radio errors"}
	qAurora      = Ref{"ionosphere", "auroras-and-polar-effects", "aurora extent"}
	qGroundCurr  = Ref{"crust", "physical-properties", "induced ground currents"}
	qIceExtent   = Ref{"crust", "ice-fields", "ice extent"}
	qQuake       = Ref{"geology", "seismology", "earthquake shaking"}
	qEruption    = Ref{"geology", "volcanism", "explosive eruption"}
	qFulgurite   = Ref{"geology", "earth-materials", "fulgurites (lightning glass)"}
	qWeathering  = Ref{"geology", "surface-processes", "chemical weathering"}
	qAerosols    = Ref{"climate", "forcings-and-drivers", "stratospheric aerosols"}
	qAlbedo      = Ref{"climate", "forcings-and-drivers", "surface albedo"}
	qCO2         = Ref{"climate", "forcings-and-drivers", "atmospheric CO2"}
)

// DefaultCausality is Erd's starter set of cause-and-effect links, events,
// feedback loops and lore.
func DefaultCausality() Causality {
	return Causality{
		// Standard unit for each quantity. Earthquake shaking is peak ground
		// acceleration; geomagnetic storms use the Dst index in nT; aurora
		// extent is the lowest latitude reached.
		Units: map[string]string{
			QuantityKey(qRain):        "mm",
			QuantityKey(qSurfTemp):    "degC",
			QuantityKey(qRunoff):      "m3-per-s",
			QuantityKey(qSediment):    "mg-per-L",
			QuantityKey(qErosion):     "t-per-ha-yr",
			QuantityKey(qLandslides):  "count",
			QuantityKey(qGroundQ):     "C",
			QuantityKey(qWildfire):    "ha",
			QuantityKey(qOceanSal):    "psu",
			QuantityKey(qCoastSed):    "m3",
			QuantityKey(qTsunami):     "m",
			QuantityKey(qSeaLevel):    "mm",
			QuantityKey(qLightning):   "flashes-per-km2-yr",
			QuantityKey(qNOx):         "ppb",
			QuantityKey(qSprites):     "count",
			QuantityKey(qIonoDisturb): "tecu",
			QuantityKey(qGeoStorm):    "nT",
			QuantityKey(qRadioErr):    "m",
			QuantityKey(qAurora):      "deg",
			QuantityKey(qGroundCurr):  "A",
			QuantityKey(qIceExtent):   "km2",
			QuantityKey(qQuake):       "g0",
			QuantityKey(qEruption):    "vei",
			QuantityKey(qFulgurite):   "count",
			QuantityKey(qWeathering):  "t-per-km2-yr",
			QuantityKey(qAerosols):    "one",
			QuantityKey(qAlbedo):      "one",
			QuantityKey(qCO2):         "ppm",
		},
		Events: []Event{
			{"rainfall", "Heavy rainfall", qRain, Up},
			{"lightning-strike", "Lightning strike", qLightning, Up},
			{"earthquake", "Large earthquake", qQuake, Up},
			{"solar-storm", "Solar storm", qGeoStorm, Up},
			{"volcanic-eruption", "Explosive volcanic eruption", qEruption, Up},
			{"ice-melt", "Ice sheet melt", qIceExtent, Down},
			{"warming", "Surface warming", qSurfTemp, Up},
		},
		Links: []Link{
			// Rain and water.
			{ID: "rain-runoff", Timescale: Days, Cause: qRain, Effect: qRunoff, Polarity: Same, Strength: Strong,
				Via: "precipitation-runoff", Lag: "minutes to hours", Duration: "hours to days", Status: Established,
				Detection: "stream gauges"},
			{ID: "rain-erosion", Timescale: Days, Cause: qRain, Effect: qErosion, Polarity: Same, Strength: Moderate,
				Via: "land-surface", Lag: "minutes", Duration: "permanent", Status: Established,
				Detection: "muddy runoff, gullies, sediment traps"},
			{ID: "rain-landslides", Timescale: Days, Cause: qRain, Effect: qLandslides, Polarity: Same, Strength: Strong,
				Threshold: "saturated soil on steep slopes", Lag: "hours to days", Duration: "permanent", Status: Established,
				Detection: "satellite imagery, slope sensors"},
			{ID: "rain-ocean-salinity", Timescale: Days, Cause: qRain, Effect: qOceanSal, Polarity: Opposite, Strength: Weak,
				Via: "sea-surface", Lag: "immediate", Duration: "days to weeks", Status: Established,
				Detection: "salinity satellites (SMAP, SMOS), Argo floats", Note: "rain on the sea freshens a thin surface layer"},
			{ID: "runoff-ocean-salinity", Timescale: Days, Cause: qRunoff, Effect: qOceanSal, Polarity: Opposite, Strength: Moderate,
				Via: "estuary", Lag: "hours to days", Duration: "days to months", Status: Established,
				Detection: "river plumes on satellite images, estuary salinity probes"},
			{ID: "erosion-sediment", Timescale: Days, Cause: qErosion, Effect: qSediment, Polarity: Same, Strength: Strong,
				Lag: "hours", Duration: "days", Status: Established, Detection: "turbidity sensors"},
			{ID: "sediment-coast", Timescale: Years, Cause: qSediment, Effect: qCoastSed, Polarity: Same, Strength: Moderate,
				Via: "estuary", Lag: "days", Duration: "years to permanent", Status: Established,
				Detection: "deltas, sediment cores"},
			{ID: "temperature-rain", Timescale: Years, Cause: qSurfTemp, Effect: qRain, Polarity: Same, Strength: Moderate,
				Lag: "days to months", Duration: "while warm", Status: Established,
				Note: "warmer air holds about 7% more water vapor per °C"},
			{ID: "rain-weathering", Timescale: Geologic, Cause: qRain, Effect: qWeathering, Polarity: Same, Strength: Weak,
				Lag: "years", Duration: "geologic", Status: Established, Detection: "dissolved ions in rivers"},
			{ID: "weathering-co2", Timescale: Geologic, Cause: qWeathering, Effect: qCO2, Polarity: Opposite, Strength: Weak,
				Lag: "thousands of years", Duration: "geologic", Status: Established,
				Note: "silicate weathering locks CO2 into carbonate rock"},
			{ID: "co2-temperature", Timescale: Centuries, Cause: qCO2, Effect: qSurfTemp, Polarity: Same, Strength: Strong,
				Lag: "years to decades", Duration: "centuries", Status: Established, Detection: "global temperature records"},

			// Lightning.
			{ID: "lightning-ground-charge", Timescale: Instant, Cause: qLightning, Effect: qGroundQ, Polarity: Same, Strength: Moderate,
				Via: "land-surface", Lag: "instant", Duration: "continuous", Status: Established,
				Detection: "fair-weather electric field meters",
				Note:      "most strikes carry negative charge down, keeping Earth's surface negative in the global electric circuit"},
			{ID: "lightning-nox", Timescale: Instant, Cause: qLightning, Effect: qNOx, Polarity: Same, Strength: Moderate,
				Lag: "instant", Duration: "days", Status: Established, Note: "fixes nitrogen that rain carries to soil"},
			{ID: "lightning-wildfire", Timescale: Days, Cause: qLightning, Effect: qWildfire, Polarity: Same, Strength: Moderate,
				Threshold: "dry fuel, little rain", Lag: "minutes to days", Duration: "days to weeks", Status: Established,
				Detection: "fire satellites, lookouts"},
			{ID: "lightning-sprites", Timescale: Instant, Cause: qLightning, Effect: qSprites, Polarity: Same, Strength: Weak,
				Via: "thermosphere-ionosphere", Threshold: "strong positive strokes", Lag: "milliseconds", Duration: "milliseconds",
				Status: Established, Detection: "low-light cameras, the ISS"},
			{ID: "lightning-fulgurite", Timescale: Instant, Cause: qLightning, Effect: qFulgurite, Polarity: Same, Strength: Weak,
				Threshold: "strike into sand or rock", Lag: "instant", Duration: "permanent", Status: Established},

			// Earthquakes.
			{ID: "quake-landslides", Timescale: Instant, Cause: qQuake, Effect: qLandslides, Polarity: Same, Strength: Strong,
				Threshold: "steep, weak slopes", Lag: "seconds", Duration: "permanent", Status: Established},
			{ID: "quake-tsunami", Timescale: Days, Cause: qQuake, Effect: qTsunami, Polarity: Same, Strength: Strong,
				Threshold: "shallow undersea quake, usually magnitude 7 or more, with vertical seafloor motion",
				Lag:       "minutes to hours", Duration: "hours", Status: Established, Detection: "DART buoys, tide gauges"},
			{ID: "tsunami-erosion", Timescale: Days, Cause: qTsunami, Effect: qErosion, Polarity: Same, Strength: Strong,
				Via: "coastline", Lag: "minutes", Duration: "permanent", Status: Established, Detection: "tsunami deposits"},
			{ID: "quake-ionosphere", Timescale: Instant, Cause: qQuake, Effect: qIonoDisturb, Polarity: Same, Strength: Weak,
				Via: "thermosphere-ionosphere", Lag: "about 10 minutes", Duration: "an hour or so", Status: Established,
				Detection: "GPS total electron content", Note: "sound waves from the ground rise and ripple the ionosphere"},

			// Space weather.
			{ID: "storm-radio", Timescale: Days, Cause: qGeoStorm, Effect: qRadioErr, Polarity: Same, Strength: Strong,
				Lag: "minutes to hours", Duration: "hours to days", Status: Established},
			{ID: "storm-aurora", Timescale: Days, Cause: qGeoStorm, Effect: qAurora, Polarity: Same, Strength: Strong,
				Lag: "minutes", Duration: "hours", Status: Established, Detection: "the naked eye"},
			{ID: "storm-ground-currents", Timescale: Days, Cause: qGeoStorm, Effect: qGroundCurr, Polarity: Same, Strength: Moderate,
				Lag: "minutes", Duration: "hours", Status: Established, Detection: "magnetometers, power-grid monitors"},

			// Volcanoes and ice.
			{ID: "eruption-aerosols", Timescale: Years, Cause: qEruption, Effect: qAerosols, Polarity: Same, Strength: Strong,
				Threshold: "sulfur reaching the stratosphere", Lag: "weeks", Duration: "1 to 3 years", Status: Established},
			{ID: "aerosols-temperature", Timescale: Years, Cause: qAerosols, Effect: qSurfTemp, Polarity: Opposite, Strength: Moderate,
				Lag: "months", Duration: "1 to 3 years", Status: Established, Note: "Pinatubo (1991) cooled Earth about 0.5 °C"},
			{ID: "eruption-lightning", Timescale: Instant, Cause: qEruption, Effect: qLightning, Polarity: Same, Strength: Weak,
				Lag: "instant", Duration: "during the eruption", Status: Established, Note: "volcanic lightning in ash plumes"},
			{ID: "ice-albedo", Timescale: Years, Cause: qIceExtent, Effect: qAlbedo, Polarity: Same, Strength: Strong,
				Lag: "seasons", Duration: "while ice is gone", Status: Established},
			{ID: "albedo-temperature", Timescale: Years, Cause: qAlbedo, Effect: qSurfTemp, Polarity: Opposite, Strength: Strong,
				Lag: "seasons", Duration: "while albedo is low", Status: Established},
			{ID: "temperature-ice", Timescale: Centuries, Cause: qSurfTemp, Effect: qIceExtent, Polarity: Opposite, Strength: Strong,
				Lag: "seasons to centuries", Duration: "long", Status: Established},
			{ID: "ice-ocean-salinity", Timescale: Years, Cause: qIceExtent, Effect: qOceanSal, Polarity: Same, Strength: Moderate,
				Via: "ice-ocean", Lag: "months", Duration: "years", Status: Established, Note: "meltwater freshens the sea"},
			{ID: "ice-sea-level", Timescale: Centuries, Cause: qIceExtent, Effect: qSeaLevel, Polarity: Opposite, Strength: Strong,
				Via: "ice-ocean", Lag: "years", Duration: "centuries", Status: Established, Detection: "satellite altimetry, tide gauges",
				Note: "land ice only; floating sea ice barely changes sea level"},
		},
		Loops: []Loop{
			{ID: "ice-albedo-feedback", Name: "Ice-albedo feedback",
				Links: []string{"ice-albedo", "albedo-temperature", "temperature-ice"},
				Note:  "less ice, darker surface, more warming, less ice"},
			{ID: "weathering-thermostat", Name: "Carbon-silicate weathering thermostat",
				Links: []string{"temperature-rain", "rain-weathering", "weathering-co2", "co2-temperature"},
				Note:  "warmth brings rain, rain weathers rock, weathering pulls CO2 down, Earth cools. Works over hundreds of thousands of years."},
		},
		Lore: []Lore{
			{ID: "red-sky", OriginYear: 80, Statement: "Red sky at night, sailor's delight; red sky in morning, sailor's warning",
				Origin: "sailors' and shepherds' lore, recorded in Matthew 16:2–3", Perceived: "watching the sky at sunrise and sunset",
				Verdict: Holds, Today: "works in mid-latitudes where weather moves west to east: an evening red sky means clear, dry air to the west"},
			{ID: "ring-around-moon", Statement: "Ring around the moon means rain soon",
				Origin: "folk weather lore across many cultures", Perceived: "halos seen around the Moon",
				Verdict: Refined, Today: "the halo comes from high cirrostratus ice clouds that often run ahead of a warm front, so rain within a day or two is likely but not certain"},
			{ID: "lightning-twice", Statement: "Lightning never strikes the same place twice",
				Origin: "popular saying, 19th century", Perceived: "rarity of strikes seen by one person",
				Verdict: Disproven, Today: "tall points get hit again and again; the Empire State Building takes about 20 strikes a year",
				Links: []string{"lightning-ground-charge"}},
			{ID: "volcano-cooling", OriginYear: 1784, Statement: "Volcanic eruptions cool the climate",
				Origin: "Benjamin Franklin, 1784, after the Laki eruption and a hard winter", Perceived: "a dry fog and a dim sun over Europe",
				Verdict: Holds, Today: "confirmed by Tambora (1815, the Year Without a Summer) and Pinatubo (1991, about 0.5 °C cooling)",
				Links: []string{"eruption-aerosols", "aerosols-temperature"}},
			{ID: "continental-drift", OriginYear: 1912, Statement: "The continents move",
				Origin: "Alfred Wegener, 1912", Perceived: "matching coastlines, fossils and rocks across oceans",
				Verdict: Refined, Today: "rejected for decades, then confirmed by seafloor spreading in the 1960s and reborn as plate tectonics"},
			{ID: "animals-sense-quakes", OriginYear: -373, Statement: "Animals sense earthquakes before they strike",
				Origin: "ancient Greece, reported before the destruction of Helike in 373 BC", Perceived: "animals fleeing or acting strangely beforehand",
				Verdict: Debated, Today: "animals can react to the first fast waves seconds before the shaking; warnings days ahead have never been shown reliably"},
			{ID: "rain-follows-plow", OriginYear: 1881, Statement: "Rain follows the plow",
				Origin: "Great Plains settlers and promoters, 1870s–1880s", Perceived: "a run of wet years as farms spread west",
				Verdict: Disproven, Today: "the wet years were natural variability; the droughts returned and the 1930s Dust Bowl followed",
				Links: []string{"rain-erosion"}},
			{ID: "earthquake-weather", OriginYear: -350, Statement: "Hot, still weather brings earthquakes",
				Origin: "Aristotle, about 350 BC, who thought winds trapped in caverns caused quakes", Perceived: "quakes remembered on calm, hot days",
				Verdict: Disproven, Today: "earthquakes start kilometers down and show no link to the weather above"},
		},
	}
}
