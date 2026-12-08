# Erd domain map

Erd will make old things new again. It models the Earth as a set of entities that interface with each other inside Erd's project space. Each entity is split into domains, and each domain lists its first sub-domains.

Agreed with Chris on 2026-12-08. This file is the source of truth: the Go package embeds and parses it, so keep the format (`## Entity`, `N. **Domain**: sub, sub`, nested `    - ` items). Items marked *(speculative)* or *(theoretical)* are open questions or design concepts, not settled science.

**Entities:** [Climate](#climate) · [Weather](#weather) · [Geology](#geology) · [Watersheds](#watersheds) · [Oceans](#oceans) · [Atmosphere layers](#atmosphere-layers) · [Ionosphere](#ionosphere) · [Crust](#crust) · [Mantle](#mantle) · [Core](#core) · [Transition zones](#transition-zones) · [Terrain](#terrain) · [Perception](#perception) · [Timespan](#timespan) · [Observer](#observer) · [Cause and effect](#cause-and-effect)

---

## Climate
Long-run averages and the system that sets them.

1. **System components**: atmosphere, hydrosphere, cryosphere, biosphere, lithosphere
2. **Forcings and drivers**: solar output, orbital (Milankovitch) cycles, greenhouse gases, aerosols and volcanic activity, land use and albedo
3. **Feedbacks and cycles**: carbon cycle, water cycle, ice-albedo feedback, cloud feedback
4. **Circulation and oscillations**: Hadley, Ferrel and polar cells, ENSO, NAO, PDO, monsoons, thermohaline circulation
5. **Classification and zones**: Köppen classes, biomes, scale (micro, regional, global)
6. **Paleoclimate and records**: ice cores, tree rings, sediments, glacial and interglacial periods, instrumental record
7. **Projection and change**: models and scenarios, trends, extremes

## Weather
What is happening now and over the next few days.

1. **State variables**: temperature, pressure, humidity, wind speed and direction, visibility
2. **Clouds and moisture**: cloud types, condensation, fog, dew and frost
3. **Precipitation**: rain, snow, sleet, hail, freezing rain, intensity and accumulation
4. **Systems and fronts**: highs and lows, warm/cold/occluded fronts, air masses, jet stream
5. **Severe weather**: thunderstorms and lightning, tornadoes, tropical cyclones, blizzards, heat waves, derechos
6. **Local phenomena**: sea and land breezes, mountain and valley winds, lake-effect snow, urban heat islands
7. **Observation and forecasting**: stations, radar, satellites, weather balloons, numerical models, nowcasting

## Geology
Materials and processes that run through all the solid-Earth entities.

1. **Earth materials**: minerals, igneous/sedimentary/metamorphic rock, the rock cycle, soils
2. **Plate tectonics**: divergent, convergent and transform boundaries, seafloor spreading, subduction, continental drift
3. **Structural geology**: folds, faults, joints, stress and strain, mountain building
4. **Volcanism**: volcano types, magma and lava, eruptions, hotspots
5. **Seismology**: earthquakes, seismic waves, fault rupture, tsunamis
6. **Surface processes**: weathering, erosion, deposition, mass wasting, glaciation
7. **Geologic time and history**: stratigraphy, fossils, radiometric dating, geologic time scale
8. **Earth resources**: ores, fossil fuels, groundwater, geothermal energy
9. **Geophysics and gravitational forces**: gravity field, lunar and solar tidal pull, solid-earth tides, isostasy, rotation and precession, geomagnetism, heat flow

## Watersheds
1. **Basin structure**: drainage divides, basin hierarchy and stream order, catchment area and shape
2. **Surface water**: rivers and streams, lakes and reservoirs, wetlands, floodplains
3. **Groundwater**: aquifers, recharge and discharge zones, springs, water table
4. **Hydrologic flow**: infiltration, runoff, evapotranspiration, streamflow and discharge, water balance
5. **Water quality**: sediment load, nutrients, pollutants, temperature, dissolved oxygen
6. **Ecology**: riparian zones, aquatic habitats, fish passage and connectivity
7. **Hazards and extremes**: floods, droughts, channel migration
8. **Human use and management**: dams and diversions, irrigation, urban water, land-use effects, water rights
9. **Water properties and state**: salinity (fresh, brackish, saline; estuaries), temperature, liquid versus frozen (snowpack, glaciers, lake and river ice, permafrost)

## Oceans
1. **Physical properties**: salinity, temperature, density, pressure, light penetration
2. **Water state and ice**: liquid ocean versus sea ice, ice shelves and icebergs, freshwater inputs from rivers and meltwater
3. **Structure and zones**: depth layers (surface, thermocline, deep, abyssal, hadal), coastal versus open ocean, ocean basins
4. **Currents and circulation**: surface currents and gyres, upwelling, thermohaline circulation
5. **Tides and waves**: lunar and solar tides, wind waves, swell, tsunamis, storm surge
6. **Seafloor**: continental shelf and slope, ridges, trenches, seamounts, sediments, hydrothermal vents
7. **Chemistry**: dissolved gases, carbon uptake, acidity, nutrients
8. **Marine life**: plankton, food webs, reefs, deep-sea ecosystems
9. **Ocean–atmosphere exchange**: heat and moisture transfer, evaporation, hurricane fuel
10. **Human use and impact**: fisheries, shipping, pollution, sea level rise

## Atmosphere layers
1. **Troposphere**: surface to ~12 km, weather, boundary layer
2. **Stratosphere**: ~12–50 km, ozone layer, temperature inversion
3. **Mesosphere**: ~50–85 km, coldest layer, meteors, noctilucent clouds
4. **Thermosphere**: ~85–600 km, extreme temperatures, auroras, ISS orbit
5. **Exosphere**: outer fringe fading into space
6. **Boundaries**: tropopause, stratopause, mesopause, thermopause, Kármán line
7. **Composition**: nitrogen, oxygen, argon, trace gases, water vapor, aerosols, change with height
8. **Physical profiles**: temperature, pressure and density versus altitude
9. **Radiation and energy**: incoming sunlight, UV absorption, greenhouse effect, outgoing heat
10. **Vertical motion and exchange**: convection, atmospheric waves, mixing between layers
11. **Atmospheric electricity**: lightning, sprites, elves, blue jets, gigantic jets, global electric circuit, terrestrial gamma-ray flashes
12. **Atmospheric entry and flight**: entry interface (~120 km), re-entry corridor, skip entry, aerobraking, drag and orbital decay, plasma-sheath radio blackout

## Ionosphere
1. **Regions**: D, E, F1 and F2 layers, day and night changes
2. **Ionization sources**: solar UV and X-rays, cosmic rays, magnetospheric particles
3. **Plasma properties**: electron density, total electron content (TEC), ion composition, temperature
4. **Variability**: daily, seasonal, 11-year solar cycle, latitude (equatorial, mid-latitude, polar)
5. **Space weather**: solar flares, coronal mass ejections, geomagnetic storms, sudden ionospheric disturbances
6. **Auroras and polar effects**: northern and southern lights, polar cap absorption
7. **Coupling with below**: sprites and jets, upward-propagating waves, earthquake and volcano signals
8. **Radio propagation**: shortwave skip, HF communication, GPS errors, radio blackouts
9. **Observation**: ionosondes, incoherent scatter radar, GPS-based monitoring, satellites

## Crust
1. **Crust types**: continental versus oceanic
2. **Structure and thickness**: upper and lower crust, ~5–70 km thickness, crustal roots
3. **Composition**: elements, minerals, felsic versus mafic
4. **Physical properties**: density, geothermal gradient, pressure, seismic velocity
5. **Crustal provinces**: cratons and shields, orogenic belts, rifts, basins, continental margins
6. **Formation and recycling**: creation at ridges and arcs, destruction at subduction zones, crustal growth through time
7. **Lower boundary**: the Moho
8. **Lithosphere context**: crust plus rigid upper mantle as tectonic plates
9. **Deep exploration**: superdeep boreholes, seismic surveys, gravity and magnetic mapping
10. **Historical crust movement**: supercontinents (Rodinia, Pangaea and others), paleogeography, paleomagnetic reconstructions, plate speeds, past coastlines and sea levels
11. **Ice fields**: ice sheets, ice caps and icefields, thickness and volume, glacial isostatic loading and rebound, bedrock beneath the ice

## Mantle
1. **Divisions**: upper mantle, lithospheric mantle, asthenosphere, lower mantle
2. **Composition**: peridotite, olivine and its high-pressure forms, bridgmanite
3. **Physical properties**: temperature, pressure, density, viscosity, seismic velocity
4. **Mantle convection**: solid-state flow, convection cells, driving plate motion
5. **Plumes and hotspots**: deep plumes, large igneous provinces
6. **Subducted slabs**: sinking plates, slab graveyards
7. **Deep structures**: large low-shear-velocity provinces (LLSVPs), ultra-low velocity zones
8. **Water and volatiles**: water in mantle minerals, deep carbon cycle
9. **Heat and evolution**: heat flow, secular cooling since early Earth
10. **Observation**: seismic tomography, mantle xenoliths, high-pressure experiments
11. **Thermal flows and fluids**: conduction, convection, advection, geotherms, melts, supercritical and hydrothermal fluids
12. **Magnetism and core coupling**: Curie temperature (mantle too hot to hold permanent magnetism), core–mantle boundary heat flux steering the geodynamo, influence on reversal frequency and superchrons, lower-mantle conductivity filtering the field, electromagnetic/gravitational/viscous coupling and length-of-day changes

## Core
1. **Divisions**: liquid outer core, solid inner core, innermost inner core
2. **Composition**: iron, nickel, light elements (S, O, Si, H, C)
3. **Physical properties**: temperature, pressure, density, seismic velocity
4. **Geodynamo**: how flowing liquid iron generates the magnetic field
5. **Magnetic field behavior**: reversals, excursions, pole drift, South Atlantic Anomaly
6. **Inner core growth**: freezing over time, age, latent heat and light elements powering the dynamo
7. **Inner core dynamics**: differential rotation, layered and uneven structure
8. **Heat budget**: heat flow into the mantle, radioactive heating, cooling history
9. **Observation**: core-crossing seismic waves, paleomagnetism, satellite field mapping, lab experiments
10. **Large-scale vibrations and external forcing**:
    - Solar and lunar tides and precession stirring the core (possible dynamo driver)
    - Space-weather electromagnetic induction (deeper for slower changes; core largely shielded)
    - Earth's free oscillations, the background "hum", the Slichter mode (unconfirmed)
    - **Penetration-depth spectrum**: microwaves (cm–m), ground-penetrating radar (tens of m), ULF/ELF magnetotellurics (hundreds of km), cosmic-ray muons (km), neutrinos (whole Earth; neutrino tomography, geoneutrinos)
    - Coupling of solar oscillations into Earth's interior *(speculative)*

## Transition zones
Every boundary where one Erd entity meets another. The shared properties are the generic interface any two entities use to talk to each other.

1. **Mantle transition zone**: 410 and 660 km phase changes, water storage, stalled slabs
2. **Crust–mantle**: the Moho
3. **Core–mantle**: the D″ layer, heat and chemical exchange, plume origins
4. **Inner–outer core**: the freezing boundary
5. **Land–ocean**: coastlines, estuaries, continental shelves, moving shorelines
6. **Ocean–atmosphere**: sea surface, spray, heat and gas exchange
7. **Land–atmosphere**: boundary layer, soil moisture, vegetation exchange
8. **Ice boundaries**: ice–ocean (shelves, grounding lines), ice–bedrock, snow lines, permafrost edges
9. **Atmosphere–space**: the pauses, Kármán line, ionosphere–magnetosphere coupling
10. **Ecological transitions**: treelines, biome edges, wetland margins
11. **Shared properties**: gradients, sharpness, movement over time, fluxes of heat, matter and energy

## Terrain
1. **Elevation and shape**: height, slope, aspect, relief, curvature
2. **Landforms**: mountains, plateaus, plains, valleys, canyons, hills, basins
3. **Landform origins**: tectonic, volcanic, fluvial, glacial, aeolian, coastal, karst
4. **Surface cover**: rock, soil, sand, vegetation, snow and ice, water, urban
5. **Seafloor terrain**: one surface model for land and sea
6. **Scale**: continental, regional, local, micro-terrain
7. **Terrain change**: erosion, uplift, landslides, coastline retreat, human reshaping
8. **Terrain effects**: steering wind, rain shadows, water flow, sunlight, microclimates
9. **Travel and access**: passability, roughness, routes, historic paths
10. **Mapping and data**: elevation models, lidar, satellite and sonar mapping, projections and coordinates

## Perception
*How* Erd's entities are sensed and understood.

1. **Human senses**: sight, hearing, touch, smell, temperature, pressure, balance, and their limits
2. **Extended senses**: thermometers, seismometers, radar, telescopes, satellites
3. **Signal spectrum**: light, sound, vibration, particles (see Core's penetration-depth spectrum)
4. **Scale beyond human**: too slow, fast, large, small or deep to sense directly
5. **Interpretation**: models, inference, pattern recognition
6. **Uncertainty and illusion**: measurement error, data gaps, bias, mirages and other illusions
7. **Cultural and historical perception**: traditional knowledge, old maps, myths, how earlier peoples read land, sky and seasons
8. **Representation**: maps, visualizations, sonification, simulations
9. **Animal and non-human perception**: magnetoreception, infrasound, other senses
    - **Migration patterns and frequencies**: routes and flyways, daily/seasonal/yearly/multi-year cycles, navigation cues (magnetic field, stars, sun, smell, landmarks), shifts with climate and terrain

## Timespan
1. **Scales**: seconds to billions of years
2. **Calendars and clocks**: human calendars, atomic time, astronomical time, conversions
3. **Geologic time**: eons, eras, periods, epochs
4. **Cycles and rhythms**: day and night, tides, seasons, solar cycle, Milankovitch cycles, migration timing
5. **Events and durations**: instant events, episodes, lifetimes
6. **Rates of change**: cm/year plate motion to m/s river flow
7. **Dating methods**: radiometric, tree rings, ice layers, sediment layers, historical records
8. **Past, present and future**: history, real time, forecasts and projections
9. **Time resolution and uncertainty**: precision shrinking with age
10. **Earth's changing clock**: tidal slowing of Earth's spin, leap seconds
11. **Micro timing and decay**: half-lives from fractions of a second to billions of years, carbon-14 (~5,730 years), atomic transitions defining the second
12. **Relativity, mass and light**: gravitational time dilation (GPS corrects ~38 µs/day), light travel time (sunlight ~8 min 20 s old)
13. **Cosmic motion**: orbit around the Sun, the galactic year (~230 million years), the Orion Spur, the Sun's oscillation through the galactic disk, links to ice ages or extinctions *(speculative)*

## Observer
*Who* is observing and *from where*.

1. **Observer types**: people, communities, instruments, satellites, animals, simulated and AI observers
2. **Position and vantage**: location, altitude or depth, ground, air, orbit, underground
3. **Reference frames**: Earth-fixed, Sun-centered, galactic
4. **Moment of observation**: tied to Timespan
5. **Capabilities**: senses and instruments, tied to Perception
6. **Observer influence**: observing changes the observed; humans reshaping the Earth they study
7. **Records and provenance**: who recorded what, trust, reviving old observations
8. **Roles and perspectives**: scientist, farmer, sailor, traveler, traditional knowledge keeper
9. **The user's viewpoint**: a person's window into Erd, choosing where and when to look
10. **The grand observer** *(theoretical)*:
    - Sees the galaxy, the solar system and Earth as three nested entities
    - Passes ("tunnels") only into the adjacent level, never skipping a level or jumping to a different state
    - "Tunnel" is metaphorical, not quantum tunneling in the physics sense
    - Doubles as Erd's zoom and navigation rule

## Cause and effect
What happens when: how a change in one entity sets off changes in others. Added 2026-12-08.

1. **Events**: things that happen with a size, such as rainfall, a lightning strike, an earthquake, a solar storm, an eruption
2. **Links**: one cause leading to one effect, polarity (same or opposite direction), strength, where the effect lands (entity, domain, quantity)
3. **Pathways**: the boundary an effect travels through
4. **Chains and cascades**: links joined end to end, such as rain to runoff to estuary to lower ocean salinity
5. **Feedback loops**: reinforcing loops, balancing loops
6. **Thresholds and tipping points**: effects that start only past a level, such as landslides after heavy enough rain
7. **Timing**: lag before the effect shows, how long it lasts
8. **Confidence**: established, speculative, theoretical
9. **Detection**: how an observer would notice the effect
10. **Historical lineage**: claims made by earlier peoples and earlier science, where each came from, how it was perceived, and whether it holds today (holds, refined, overturned, debated, untested)
