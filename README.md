# Erd

Erd will make old things new again. It models the Earth as sixteen entities (Climate, Weather, Geology, Watersheds, Oceans, Atmosphere layers, Ionosphere, Crust, Mantle, Core, Transition zones, Terrain, Perception, Timespan, Observer, Cause and effect) that interface with each other across boundaries.

- [docs/domain-map.md](docs/domain-map.md) lists every entity's domains and sub-domains. It is the source of truth: the Go package embeds and parses it.
- `boundaries_default.go` defines where entities meet, built from the Transition zones entity. Each boundary records its gradients, sharpness, whether it moves, and the fluxes (heat, water, matter, charge and so on) that cross it.
- `causality_default.go` holds the Cause and effect entity: links (rain raises erosion, lowers ocean salinity; lightning charges the ground), events to trace, feedback loops, and historical claims with how they hold up today.
- `scale.go` holds the grand observer, which moves between galaxy, solar system and Earth one level at a time.

## Try it

```sh
go test ./...
go run ./cmd/erd                   # entities and their neighbors
go run ./cmd/erd path core weather # boundaries crossed from one entity to another
go run ./cmd/erd trace rainfall     # everything one event sets off
go run ./cmd/erd trace ice-melt centuries
go run ./cmd/erd loops             # feedback loops, reinforcing or balancing
go run ./cmd/erd lineage           # historical claims and today's verdicts
go run ./cmd/erd json              # full model as JSON, for a React client
```
