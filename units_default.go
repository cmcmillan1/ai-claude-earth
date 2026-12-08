package erd

import "strings"

// unit builders keep the table below readable.
func siBase(id, sym, name, kind string, ents ...string) Unit {
	return Unit{ID: id, Symbol: sym, Name: name, Kind: kind, System: "si-base", SIUnit: id, ToSI: &ToSI{Factor: 1}, Scale: Linear, Entities: ents}
}

func siDerived(id, sym, name, kind string, ents ...string) Unit {
	u := siBase(id, sym, name, kind, ents...)
	u.System = "si-derived"
	return u
}

func lin(id, sym, name, kind, system, si string, factor, offset float64, ents ...string) Unit {
	return Unit{ID: id, Symbol: sym, Name: name, Kind: kind, System: system, SIUnit: si, ToSI: &ToSI{Factor: factor, Offset: offset}, Scale: Linear, Entities: ents}
}

func nonlin(id, sym, name, kind, system, si string, scale UnitScale, note string, ents ...string) Unit {
	return Unit{ID: id, Symbol: sym, Name: name, Kind: kind, System: system, SIUnit: si, Scale: scale, Note: note, Entities: ents}
}

const (
	year   = 31557600.0 // Julian year in seconds
	c0     = 299792458.0
	planck = 6.62607015e-34
	eV     = 1.602176634e-19
)

// DefaultUnits is Erd's starter set of units: SI, common prefixed and
// accepted units, earth-science and space units, and the units of spectrum
// analysis.
func DefaultUnits() []Unit {
	us := []Unit{
		// SI base units.
		siBase("m", "m", "metre", "length"),
		siBase("kg", "kg", "kilogram", "mass"),
		siBase("s", "s", "second", "time", "timespan"),
		siBase("A", "A", "ampere", "electric current", "crust", "ionosphere"),
		siBase("K", "K", "kelvin", "temperature"),
		siBase("mol", "mol", "mole", "amount of substance"),
		siBase("cd", "cd", "candela", "luminous intensity", "perception"),

		// Coherent SI derived units.
		siDerived("one", "1", "one (dimensionless)", "dimensionless", "climate"),
		siDerived("rad", "rad", "radian", "plane angle"),
		siDerived("sr", "sr", "steradian", "solid angle"),
		siDerived("Hz", "Hz", "hertz", "frequency", "ionosphere", "core"),
		siDerived("N", "N", "newton", "force"),
		siDerived("Pa", "Pa", "pascal", "pressure"),
		siDerived("J", "J", "joule", "energy"),
		siDerived("W", "W", "watt", "power"),
		siDerived("C", "C", "coulomb", "electric charge", "atmosphere-layers", "terrain"),
		siDerived("V", "V", "volt", "electric potential"),
		siDerived("F", "F", "farad", "capacitance"),
		siDerived("ohm", "Ω", "ohm", "electric resistance"),
		siDerived("S", "S", "siemens", "electric conductance"),
		siDerived("Wb", "Wb", "weber", "magnetic flux"),
		siDerived("T", "T", "tesla", "magnetic flux density", "core"),
		siDerived("H", "H", "henry", "inductance"),
		siDerived("lm", "lm", "lumen", "luminous flux", "perception"),
		siDerived("lx", "lx", "lux", "illuminance", "perception"),
		siDerived("Bq", "Bq", "becquerel", "radioactivity", "timespan"),
		siDerived("Gy", "Gy", "gray", "absorbed dose"),
		siDerived("Sv", "Sv", "sievert", "equivalent dose"),
		siDerived("kat", "kat", "katal", "catalytic activity"),
		siDerived("m2", "m²", "square metre", "area"),
		siDerived("m3", "m³", "cubic metre", "volume", "oceans"),
		siDerived("m-per-s", "m/s", "metre per second", "speed", "weather"),
		siDerived("m-per-s2", "m/s²", "metre per second squared", "acceleration", "geology"),
		siDerived("per-s2", "s⁻²", "per second squared", "gravity gradient", "geology"),
		siDerived("m3-per-s", "m³/s", "cubic metre per second", "volume flow", "watersheds"),
		siDerived("kg-per-m3", "kg/m³", "kilogram per cubic metre", "density", "mantle", "core", "oceans"),
		siDerived("kg-per-m2-s", "kg/(m²·s)", "kilogram per square metre per second", "mass flux", "terrain", "geology"),
		siDerived("W-per-m2", "W/m²", "watt per square metre", "irradiance and heat flux", "climate", "mantle"),
		siDerived("W-per-m-K", "W/(m·K)", "watt per metre kelvin", "thermal conductivity", "crust", "mantle"),
		siDerived("W-per-sr", "W/sr", "watt per steradian", "radiant intensity"),
		siDerived("W-per-m2-Hz", "W/(m²·Hz)", "watt per square metre per hertz", "spectral flux density"),
		siDerived("W-per-Hz", "W/Hz", "watt per hertz", "power spectral density"),
		siDerived("V2-per-Hz", "V²/Hz", "volt squared per hertz", "power spectral density"),
		siDerived("m2-per-s4-Hz", "(m/s²)²/Hz", "acceleration squared per hertz", "power spectral density", "geology"),
		siDerived("T2-per-Hz", "T²/Hz", "tesla squared per hertz", "power spectral density", "core", "ionosphere"),
		siDerived("Pa-s", "Pa·s", "pascal second", "dynamic viscosity", "mantle", "core"),
		siDerived("A-per-m", "A/m", "ampere per metre", "magnetic field strength"),
		siDerived("V-per-m", "V/m", "volt per metre", "electric field", "atmosphere-layers"),
		siDerived("S-per-m", "S/m", "siemens per metre", "electrical conductivity", "mantle", "oceans"),
		siDerived("ohm-m", "Ω·m", "ohm metre", "electrical resistivity", "crust"),
		siDerived("per-m", "m⁻¹", "reciprocal metre", "wavenumber"),
		siDerived("per-m2", "m⁻²", "per square metre", "areal density", "ionosphere", "atmosphere-layers"),
		siDerived("per-m2-s", "m⁻²·s⁻¹", "per square metre per second", "areal rate", "atmosphere-layers"),
		siDerived("mol-per-m3", "mol/m³", "mole per cubic metre", "concentration"),
		siDerived("mol-per-kg", "mol/kg", "mole per kilogram", "molality", "oceans"),

		// Prefixed SI units.
		lin("km", "km", "kilometre", "length", "si-prefixed", "m", 1e3, 0),
		lin("cm", "cm", "centimetre", "length", "si-prefixed", "m", 1e-2, 0),
		lin("mm", "mm", "millimetre", "length", "si-prefixed", "m", 1e-3, 0, "weather", "oceans"),
		lin("um", "µm", "micrometre", "length", "si-prefixed", "m", 1e-6, 0),
		lin("nm", "nm", "nanometre", "length", "si-prefixed", "m", 1e-9, 0, "perception"),
		lin("g", "g", "gram", "mass", "si-prefixed", "kg", 1e-3, 0),
		lin("ms", "ms", "millisecond", "time", "si-prefixed", "s", 1e-3, 0),
		lin("us", "µs", "microsecond", "time", "si-prefixed", "s", 1e-6, 0, "timespan"),
		lin("ns", "ns", "nanosecond", "time", "si-prefixed", "s", 1e-9, 0, "timespan"),
		lin("kHz", "kHz", "kilohertz", "frequency", "si-prefixed", "Hz", 1e3, 0),
		lin("MHz", "MHz", "megahertz", "frequency", "si-prefixed", "Hz", 1e6, 0, "ionosphere"),
		lin("GHz", "GHz", "gigahertz", "frequency", "si-prefixed", "Hz", 1e9, 0),
		lin("THz", "THz", "terahertz", "frequency", "si-prefixed", "Hz", 1e12, 0),
		lin("mHz", "mHz", "millihertz", "frequency", "si-prefixed", "Hz", 1e-3, 0, "core"),
		lin("kPa", "kPa", "kilopascal", "pressure", "si-prefixed", "Pa", 1e3, 0),
		lin("hPa", "hPa", "hectopascal", "pressure", "si-prefixed", "Pa", 1e2, 0, "weather"),
		lin("MPa", "MPa", "megapascal", "pressure", "si-prefixed", "Pa", 1e6, 0, "crust"),
		lin("GPa", "GPa", "gigapascal", "pressure", "si-prefixed", "Pa", 1e9, 0, "mantle", "core"),
		lin("kJ", "kJ", "kilojoule", "energy", "si-prefixed", "J", 1e3, 0),
		lin("MJ", "MJ", "megajoule", "energy", "si-prefixed", "J", 1e6, 0),
		lin("kW", "kW", "kilowatt", "power", "si-prefixed", "W", 1e3, 0),
		lin("MW", "MW", "megawatt", "power", "si-prefixed", "W", 1e6, 0),
		lin("GW", "GW", "gigawatt", "power", "si-prefixed", "W", 1e9, 0),
		lin("TW", "TW", "terawatt", "power", "si-prefixed", "W", 1e12, 0, "mantle", "core"),
		lin("kV", "kV", "kilovolt", "electric potential", "si-prefixed", "V", 1e3, 0),
		lin("kA", "kA", "kiloampere", "electric current", "si-prefixed", "A", 1e3, 0, "atmosphere-layers"),
		lin("nT", "nT", "nanotesla", "magnetic flux density", "si-prefixed", "T", 1e-9, 0, "core", "ionosphere"),
		lin("uT", "µT", "microtesla", "magnetic flux density", "si-prefixed", "T", 1e-6, 0, "core"),
		lin("mW-per-m2", "mW/m²", "milliwatt per square metre", "heat flux", "si-prefixed", "W-per-m2", 1e-3, 0, "crust", "mantle"),
		lin("kBq", "kBq", "kilobecquerel", "radioactivity", "si-prefixed", "Bq", 1e3, 0),

		// Accepted non-SI units.
		lin("degC", "°C", "degree Celsius", "temperature", "si-derived", "K", 1, 273.15, "weather", "climate", "oceans"),
		lin("deg", "°", "degree", "plane angle", "accepted", "rad", 0.017453292519943295, 0, "terrain", "observer"),
		lin("arcmin", "′", "arcminute", "plane angle", "accepted", "rad", 2.908882086657216e-4, 0),
		lin("arcsec", "″", "arcsecond", "plane angle", "accepted", "rad", 4.84813681109536e-6, 0),
		lin("min", "min", "minute", "time", "accepted", "s", 60, 0),
		lin("h", "h", "hour", "time", "accepted", "s", 3600, 0),
		lin("d", "d", "day", "time", "accepted", "s", 86400, 0, "timespan"),
		lin("yr", "a", "year (Julian)", "time", "accepted", "s", year, 0, "timespan"),
		lin("kyr", "ka", "thousand years", "time", "accepted", "s", year*1e3, 0, "timespan", "climate"),
		lin("Myr", "Ma", "million years", "time", "accepted", "s", year*1e6, 0, "timespan", "geology"),
		lin("Gyr", "Ga", "billion years", "time", "accepted", "s", year*1e9, 0, "timespan", "geology"),
		nonlin("yr-bp", "BP", "years before present", "time before present", "domain", "s", Ordinal,
			"counted back from 1950; a position in time, not a duration", "timespan", "geology", "climate"),
		lin("L", "L", "litre", "volume", "accepted", "m3", 1e-3, 0),
		lin("km2", "km²", "square kilometre", "area", "accepted", "m2", 1e6, 0, "terrain", "crust"),
		lin("ha", "ha", "hectare", "area", "accepted", "m2", 1e4, 0, "terrain"),
		lin("km3", "km³", "cubic kilometre", "volume", "accepted", "m3", 1e9, 0, "oceans", "geology"),
		lin("t", "t", "tonne", "mass", "accepted", "kg", 1e3, 0),
		lin("Gt", "Gt", "gigatonne", "mass", "accepted", "kg", 1e12, 0, "crust", "climate"),
		lin("Da", "Da", "dalton", "mass", "accepted", "kg", 1.66053906660e-27, 0),
		lin("eV", "eV", "electronvolt", "energy", "accepted", "J", eV, 0, "ionosphere"),
		lin("keV", "keV", "kiloelectronvolt", "energy", "accepted", "J", eV*1e3, 0),
		lin("MeV", "MeV", "megaelectronvolt", "energy", "accepted", "J", eV*1e6, 0, "core"),
		lin("bar", "bar", "bar", "pressure", "accepted", "Pa", 1e5, 0),
		lin("mbar", "mbar", "millibar", "pressure", "accepted", "Pa", 1e2, 0, "weather"),
		lin("atm", "atm", "standard atmosphere", "pressure", "accepted", "Pa", 101325, 0, "atmosphere-layers"),
		lin("kWh", "kWh", "kilowatt hour", "energy", "accepted", "J", 3.6e6, 0),
		lin("km-per-h", "km/h", "kilometre per hour", "speed", "accepted", "m-per-s", 1/3.6, 0, "weather"),
		lin("knot", "kn", "knot", "speed", "accepted", "m-per-s", 1852.0/3600, 0, "oceans", "weather"),
		lin("nmi", "NM", "nautical mile", "length", "accepted", "m", 1852, 0, "oceans"),
		lin("au", "au", "astronomical unit", "length", "accepted", "m", 1.495978707e11, 0, "observer"),
		lin("ly", "ly", "light-year", "length", "accepted", "m", 9.4607304725808e15, 0, "observer", "timespan"),
		lin("pc", "pc", "parsec", "length", "accepted", "m", 3.0856775814913673e16, 0, "observer"),
		lin("angstrom", "Å", "ångström", "length", "accepted", "m", 1e-10, 0),

		// CGS units still common in geophysics and space science.
		lin("gauss", "G", "gauss", "magnetic flux density", "cgs", "T", 1e-4, 0, "core"),
		lin("oersted", "Oe", "oersted", "magnetic field strength", "cgs", "A-per-m", 79.57747154594767, 0),
		lin("erg", "erg", "erg", "energy", "cgs", "J", 1e-7, 0),
		lin("dyn", "dyn", "dyne", "force", "cgs", "N", 1e-5, 0),
		lin("gal-acc", "Gal", "gal (galileo)", "acceleration", "cgs", "m-per-s2", 1e-2, 0, "geology"),
		lin("mGal", "mGal", "milligal", "gravity anomaly", "cgs", "m-per-s2", 1e-5, 0, "geology", "crust"),
		lin("g-per-cm3", "g/cm³", "gram per cubic centimetre", "density", "cgs", "kg-per-m3", 1e3, 0, "crust", "mantle", "core"),
		lin("poise", "P", "poise", "dynamic viscosity", "cgs", "Pa-s", 0.1, 0, "mantle"),
		lin("per-cm", "cm⁻¹", "reciprocal centimetre", "wavenumber", "cgs", "per-m", 100, 0, "perception"),

		// Imperial and US customary.
		lin("mi", "mi", "mile", "length", "imperial", "m", 1609.344, 0),
		lin("ft", "ft", "foot", "length", "imperial", "m", 0.3048, 0),
		lin("in", "in", "inch", "length", "imperial", "m", 0.0254, 0, "weather"),
		lin("fathom", "ftm", "fathom", "length", "imperial", "m", 1.8288, 0, "oceans"),
		lin("acre", "ac", "acre", "area", "imperial", "m2", 4046.8564224, 0),
		lin("gal-us", "gal", "US gallon", "volume", "imperial", "m3", 3.785411784e-3, 0),
		lin("lb", "lb", "pound", "mass", "imperial", "kg", 0.45359237, 0),
		lin("mph", "mph", "mile per hour", "speed", "imperial", "m-per-s", 0.44704, 0, "weather"),
		lin("psi", "psi", "pound per square inch", "pressure", "imperial", "Pa", 6894.757293168, 0),
		lin("inHg", "inHg", "inch of mercury", "pressure", "imperial", "Pa", 3386.389, 0, "weather"),
		lin("degF", "°F", "degree Fahrenheit", "temperature", "imperial", "K", 5.0/9, 459.67*5/9, "weather"),

		// Earth-science and domain units.
		lin("g0", "g", "standard gravity", "acceleration", "domain", "m-per-s2", 9.80665, 0, "geology"),
		lin("eotvos", "E", "eötvös", "gravity gradient", "domain", "per-s2", 1e-9, 0, "geology", "crust"),
		lin("psu", "PSU", "practical salinity unit", "salinity", "domain", "one", 1e-3, 0, "oceans", "watersheds"),
		lin("g-per-kg", "g/kg", "gram per kilogram (absolute salinity)", "salinity", "domain", "one", 1e-3, 0, "oceans"),
		lin("sverdrup", "Sv", "sverdrup", "ocean volume transport", "domain", "m3-per-s", 1e6, 0, "oceans", "climate"),
		lin("mm-per-h", "mm/h", "millimetre per hour", "rain rate", "domain", "m-per-s", 1e-3/3600, 0, "weather"),
		lin("mm-per-yr", "mm/yr", "millimetre per year", "slow rate", "domain", "m-per-s", 1e-3/year, 0, "oceans", "geology", "crust"),
		lin("cm-per-yr", "cm/yr", "centimetre per year", "plate speed", "domain", "m-per-s", 1e-2/year, 0, "geology", "crust"),
		lin("mg-per-L", "mg/L", "milligram per litre", "mass concentration", "domain", "kg-per-m3", 1e-3, 0, "watersheds"),
		lin("umol-per-kg", "µmol/kg", "micromole per kilogram", "molality", "domain", "mol-per-kg", 1e-6, 0, "oceans"),
		lin("ppm", "ppm", "parts per million", "mixing ratio", "domain", "one", 1e-6, 0, "climate", "atmosphere-layers"),
		lin("ppb", "ppb", "parts per billion", "mixing ratio", "domain", "one", 1e-9, 0, "atmosphere-layers"),
		lin("ppt", "ppt", "parts per trillion", "mixing ratio", "domain", "one", 1e-12, 0),
		lin("percent", "%", "percent", "dimensionless", "domain", "one", 1e-2, 0),
		lin("permille", "‰", "per mille", "dimensionless", "domain", "one", 1e-3, 0, "climate", "geology"),
		lin("count", "#", "count", "count", "domain", "one", 1, 0),
		lin("t-per-ha-yr", "t/(ha·yr)", "tonne per hectare per year", "erosion rate", "domain", "kg-per-m2-s", 1e3/1e4/year, 0, "terrain"),
		lin("t-per-km2-yr", "t/(km²·yr)", "tonne per square kilometre per year", "denudation rate", "domain", "kg-per-m2-s", 1e3/1e6/year, 0, "geology", "watersheds"),
		lin("flashes-per-km2-yr", "fl/(km²·yr)", "lightning flashes per square kilometre per year", "flash density", "domain", "per-m2-s", 1/(1e6*year), 0, "atmosphere-layers"),
		lin("dobson", "DU", "Dobson unit", "column ozone", "domain", "per-m2", 2.6867e20, 0, "atmosphere-layers"),
		lin("tecu", "TECU", "total electron content unit", "column electron content", "domain", "per-m2", 1e16, 0, "ionosphere"),
		lin("sfu", "sfu", "solar flux unit", "spectral flux density", "domain", "W-per-m2-Hz", 1e-22, 0, "ionosphere"),
		lin("jansky", "Jy", "jansky", "spectral flux density", "domain", "W-per-m2-Hz", 1e-26, 0, "observer"),
		lin("curie", "Ci", "curie", "radioactivity", "domain", "Bq", 3.7e10, 0),
		lin("megaton-tnt", "Mt", "megaton of TNT", "energy", "domain", "J", 4.184e15, 0, "geology"),
		lin("cal", "cal", "calorie (thermochemical)", "energy", "domain", "J", 4.184, 0),
		lin("cpd", "cpd", "cycles per day", "frequency", "domain", "Hz", 1.0/86400, 0, "oceans", "geology"),
		lin("solar-mass", "M☉", "solar mass", "mass", "domain", "kg", 1.98847e30, 0, "observer"),
		lin("earth-mass", "M⊕", "Earth mass", "mass", "domain", "kg", 5.9722e24, 0, "observer"),
		lin("earth-radius", "R⊕", "Earth radius (mean)", "length", "domain", "m", 6.371e6, 0, "observer"),
		lin("solar-luminosity", "L☉", "solar luminosity", "power", "domain", "W", 3.828e26, 0, "observer"),

		// Logarithmic and ordinal scales.
		nonlin("dB", "dB", "decibel", "power ratio", "domain", "one", Log10, "10·log10 of a power ratio"),
		nonlin("dBm", "dBm", "decibel-milliwatt", "power level", "domain", "W", Log10, "power relative to 1 mW", "ionosphere"),
		nonlin("dB-per-Hz", "dB/Hz", "decibel per hertz", "spectral level", "domain", "W-per-Hz", Log10, "spectral density in decibels"),
		nonlin("octave", "oct", "octave", "frequency ratio", "domain", "one", Log2, "a doubling of frequency"),
		nonlin("decade", "dec", "decade", "frequency ratio", "domain", "one", Log10, "a tenfold change of frequency"),
		nonlin("pH", "pH", "pH", "acidity", "domain", "mol-per-m3", Log10, "−log10 of hydrogen ion activity", "oceans", "watersheds"),
		nonlin("mw", "Mw", "moment magnitude", "earthquake size", "domain", "J", Log10, "from seismic moment", "geology"),
		nonlin("ml", "ML", "local (Richter) magnitude", "earthquake size", "domain", "J", Log10, "historic scale, saturates above about 7", "geology"),
		nonlin("vei", "VEI", "volcanic explosivity index", "eruption size", "domain", "m3", Log10, "0 to 8; each step is about ten times more erupted material", "geology"),
		nonlin("mmi", "MMI", "modified Mercalli intensity", "shaking intensity", "domain", "m-per-s2", Ordinal, "I to XII, felt effects", "geology", "perception"),
		nonlin("kp", "Kp", "planetary K index", "geomagnetic activity", "domain", "T", Ordinal, "0 to 9, three-hourly", "ionosphere"),
		nonlin("beaufort", "Bft", "Beaufort wind force", "wind force", "domain", "m-per-s", Ordinal, "0 to 12, from sea state", "weather", "oceans", "perception"),
		nonlin("saffir-simpson", "Cat", "Saffir–Simpson category", "hurricane strength", "domain", "m-per-s", Ordinal, "1 to 5", "weather"),
		nonlin("ef-scale", "EF", "enhanced Fujita scale", "tornado strength", "domain", "m-per-s", Ordinal, "EF0 to EF5, from damage", "weather"),
		nonlin("mohs", "Mohs", "Mohs hardness", "mineral hardness", "domain", "one", Ordinal, "1 (talc) to 10 (diamond)", "geology"),
	}
	aliases := map[string]string{
		"m": "meter", "degC": "celsius,C", "psu": "practical salinity", "sverdrup": "Sv (ocean)", "tecu": "TEC unit",
		"yr": "annum,year", "Myr": "Ma,mega-annum", "Gyr": "Ga,giga-annum", "kyr": "ka,kilo-annum", "hPa": "millibar",
		"dobson": "DU", "g0": "gee", "nT": "gamma", "Hz": "cycles per second,cps", "count": "number",
	}
	for i := range us {
		us[i].Aliases = []string{}
		if a, ok := aliases[us[i].ID]; ok {
			us[i].Aliases = strings.Split(a, ",")
		}
		if us[i].Entities == nil {
			us[i].Entities = []string{}
		}
	}
	return us
}
