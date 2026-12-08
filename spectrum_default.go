package erd

// DefaultSpectrum is Erd's starter set of spectrum bands. Radio sub-bands
// follow the ITU names; infrared follows ISO 20473.
func DefaultSpectrum() []SpectrumBand {
	s := func(v ...string) []string { return v }
	const em, ac, se = "electromagnetic", "acoustic", "seismic"
	nm, um := 1e-9, 1e-6
	irLo, irHi := fromWavelength(780*nm, 1e-3)
	nirLo, nirHi := fromWavelength(780*nm, 3*um)
	mirLo, mirHi := fromWavelength(3*um, 50*um)
	firLo, firHi := fromWavelength(50*um, 1e-3)
	visLo, visHi := fromWavelength(380*nm, 780*nm)
	uvLo, uvHi := fromWavelength(10*nm, 400*nm)
	uvaLo, uvaHi := fromWavelength(315*nm, 400*nm)
	uvbLo, uvbHi := fromWavelength(280*nm, 315*nm)
	uvcLo, uvcHi := fromWavelength(100*nm, 280*nm)
	euvLo, euvHi := fromWavelength(10*nm, 121*nm)
	xLo, xHi := fromWavelength(0.01*nm, 10*nm)
	softLo, softHi := fromWavelength(0.1*nm, 10*nm)
	hardLo, hardHi := fromWavelength(0.01*nm, 0.1*nm)
	gammaLo := c0 / (0.01 * nm)

	bands := []SpectrumBand{
		// Electromagnetic: radio.
		band("geomagnetic-pulsations", "Geomagnetic pulsations (Pc1–Pc5)", em, "", 1.6e-3, 5,
			"reach deep into the crust and upper mantle; slower ones go deeper",
			s("magnetotelluric sounding of the crust and mantle", "space weather monitoring"), s("ionosphere", "crust", "mantle")),
		band("radio", "Radio", em, "", 3, 300e9,
			"low frequencies reflect off the ionosphere and enter seawater and rock a little; high frequencies pass through the ionosphere",
			s("communication", "radar", "radio astronomy"), s("ionosphere", "atmosphere-layers")),
		band("elf", "ELF (extremely low frequency)", em, "radio", 3, 30,
			"tens of metres into seawater; Schumann resonances circle the globe",
			s("submarine communication", "Schumann resonance studies", "lightning detection"), s("atmosphere-layers", "oceans")),
		band("slf", "SLF (super low frequency)", em, "radio", 30, 300, "", s("power grids (50–60 Hz)", "submarine communication"), nil),
		band("ulf", "ULF (ultra low frequency, ITU)", em, "radio", 300, 3e3, "", s("mine and cave communication"), s("crust")),
		band("vlf", "VLF (very low frequency)", em, "radio", 3e3, 30e3,
			"guided between ground and ionosphere around the globe; metres into seawater",
			s("lightning detection networks", "whistlers", "navigation"), s("ionosphere", "atmosphere-layers")),
		band("lf", "LF (low frequency)", em, "radio", 30e3, 300e3, "", s("time signals", "longwave broadcast"), s("timespan")),
		band("mf", "MF (medium frequency)", em, "radio", 300e3, 3e6, "absorbed by the daytime D layer, travels far at night",
			s("AM broadcast"), s("ionosphere")),
		band("hf", "HF (high frequency, shortwave)", em, "radio", 3e6, 30e6, "reflects off the ionosphere, enabling skip propagation",
			s("shortwave and amateur radio", "ionosondes", "over-the-horizon radar"), s("ionosphere")),
		band("vhf", "VHF (very high frequency)", em, "radio", 30e6, 300e6, "", s("FM broadcast", "aviation radio", "meteor scatter"), nil),
		band("uhf", "UHF (ultra high frequency)", em, "radio", 300e6, 3e9, "passes the ionosphere with small delays",
			s("GPS", "mobile phones", "Wi-Fi 2.4 GHz", "ground-penetrating radar"), s("ionosphere", "terrain")),
		band("shf", "SHF (super high frequency)", em, "radio", 3e9, 30e9, "", s("weather radar", "satellite links", "Wi-Fi 5 GHz"), s("weather")),
		band("ehf", "EHF (extremely high frequency)", em, "radio", 30e9, 300e9, "absorbed by water vapor and oxygen lines",
			s("millimetre-wave radar", "atmospheric sounding"), s("atmosphere-layers")),
		band("microwave", "Microwave", em, "radio", 300e6, 300e9,
			"centimetres to metres into soil and rock, depending on moisture",
			s("radar", "satellite soil-moisture and salinity sensing", "cosmic microwave background"), s("weather", "oceans", "terrain")),

		// Electromagnetic: infrared to gamma.
		band("terahertz", "Terahertz (submillimetre)", em, "", 300e9, 3e12, "strongly absorbed by water vapor",
			s("astronomy", "atmospheric chemistry"), s("atmosphere-layers")),
		band("infrared", "Infrared", em, "", irLo, irHi, "carries Earth's outgoing heat; absorbed by greenhouse gases",
			s("thermal imaging", "climate sensing"), s("climate", "atmosphere-layers")),
		band("near-infrared", "Near infrared (0.78–3 µm)", em, "infrared", nirLo, nirHi, "", s("vegetation sensing", "fibre optics"), s("terrain")),
		band("mid-infrared", "Mid infrared (3–50 µm)", em, "infrared", mirLo, mirHi, "Earth's thermal emission peaks near 10 µm",
			s("thermal imaging", "greenhouse effect", "wildfire detection"), s("climate", "terrain")),
		band("far-infrared", "Far infrared (50–1000 µm)", em, "infrared", firLo, firHi, "", s("astronomy"), nil),
		band("visible", "Visible light", em, "", visLo, visHi, "passes clear air; reaches about 200 m into clear ocean water",
			s("human sight", "photosynthesis"), s("perception", "oceans")),
		band("ultraviolet", "Ultraviolet", em, "", uvLo, uvHi, "mostly absorbed by ozone and oxygen",
			s("ozone chemistry", "ionizing the upper atmosphere"), s("atmosphere-layers", "ionosphere")),
		band("uv-a", "UV-A (315–400 nm)", em, "ultraviolet", uvaLo, uvaHi, "mostly reaches the ground", s("tanning", "fluorescence"), s("perception")),
		band("uv-b", "UV-B (280–315 nm)", em, "ultraviolet", uvbLo, uvbHi, "mostly absorbed by the ozone layer", s("vitamin D", "sunburn"), s("atmosphere-layers")),
		band("uv-c", "UV-C (100–280 nm)", em, "ultraviolet", uvcLo, uvcHi, "fully absorbed by ozone and oxygen", s("sterilization"), s("atmosphere-layers")),
		band("extreme-uv", "Extreme ultraviolet (10–121 nm)", em, "ultraviolet", euvLo, euvHi, "absorbed in the thermosphere, forming the ionosphere",
			s("solar monitoring"), s("ionosphere")),
		band("x-ray", "X-ray", em, "", xLo, xHi, "absorbed high in the atmosphere", s("medical imaging", "solar flare monitoring"), s("ionosphere")),
		band("soft-x-ray", "Soft X-ray", em, "x-ray", softLo, softHi, "solar flares ionize the D layer, causing radio blackouts", s("flare classification"), s("ionosphere")),
		band("hard-x-ray", "Hard X-ray", em, "x-ray", hardLo, hardHi, "", s("crystallography", "terrestrial gamma-ray flash studies"), s("atmosphere-layers")),
		band("gamma", "Gamma ray", em, "", gammaLo, 1e30, "absorbed by the atmosphere; from cosmic sources, lightning and radioactive decay in rock",
			s("radiometric surveys", "astronomy"), s("geology", "atmosphere-layers")),

		// Acoustic.
		band("infrasound", "Infrasound", ac, "", 1e-3, 20, "travels thousands of kilometres through the atmosphere",
			s("volcano and nuclear test monitoring", "elephant and whale communication"), s("atmosphere-layers", "perception")),
		band("audible", "Audible sound", ac, "", 20, 20e3, "", s("human hearing"), s("perception")),
		band("ultrasound", "Ultrasound", ac, "", 20e3, 1e9, "", s("bat and dolphin echolocation", "sonar", "medical imaging"), s("perception", "oceans")),

		// Seismic and planetary oscillations.
		band("tidal-band", "Tidal band", se, "", 1e-6, 3e-5, "the whole planet flexes",
			s("Earth tides", "ocean tides"), s("geology", "oceans")),
		band("slichter-mode", "Slichter mode (inner core oscillation)", se, "", 3.5e-5, 7e-5, "",
			s("probing the inner core"), s("core")),
		band("normal-modes", "Earth's free oscillations", se, "", 3e-4, 1e-2, "the whole planet rings after great earthquakes",
			s("imaging Earth's deep structure"), s("core", "mantle")),
		band("earth-hum", "Earth's hum", se, "normal-modes", 2e-3, 7e-3, "continuous, excited by ocean waves", s("background studies"), s("oceans", "core")),
		band("microseisms", "Microseisms", se, "", 0.05, 0.3, "ocean waves shaking the seafloor", s("ambient-noise imaging", "storm monitoring"), s("oceans", "crust")),
		band("body-waves", "Short-period body waves", se, "", 0.5, 20, "cross the whole Earth; used to locate earthquakes",
			s("earthquake location", "seismic tomography"), s("geology", "mantle", "core")),
	}
	for i := range bands {
		if bands[i].ID == "slichter-mode" {
			bands[i].Status = Speculative
		}
	}
	return bands
}
