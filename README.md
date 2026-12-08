# Erd

Erd will make old things new again. It models the Earth as sixteen entities (Climate, Weather, Geology, Watersheds, Oceans, Atmosphere layers, Ionosphere, Crust, Mantle, Core, Transition zones, Terrain, Perception, Timespan, Observer, Cause and effect) that interface with each other across boundaries.

- [docs/domain-map.md](docs/domain-map.md) lists every entity's domains and sub-domains. It is the source of truth: the Go package embeds and parses it.
- `boundaries_default.go` defines where entities meet, built from the Transition zones entity. Each boundary records its gradients, sharpness, whether it moves, and the fluxes (heat, water, matter, charge and so on) that cross it.
- `causality_default.go` holds the Cause and effect entity: links (rain raises erosion, lowers ocean salinity; lightning charges the ground), events to trace, feedback loops, and lore (historical beliefs) with how they hold up today.
- `scale.go` holds the grand observer, which moves between galaxy, solar system and Earth one level at a time.

## Try it

```sh
go test ./...
go run ./cmd/erd                   # entities and their neighbors
go run ./cmd/erd path core weather # boundaries crossed from one entity to another
go run ./cmd/erd trace rainfall     # everything one event sets off
go run ./cmd/erd trace ice-melt centuries
go run ./cmd/erd loops             # feedback loops, reinforcing or balancing
go run ./cmd/erd lore              # historical beliefs and today's verdicts
go run ./cmd/erd json              # full model as JSON, for a React client
go run ./cmd/erd export DIR        # every collection as JSON Lines, changes logged to provenance
python3 db/verify_json.py DIR      # check documents against db/json-schema and all references
```

## Database

For now the data lives as flat JSON files in Google Drive: one JSON Lines file (one document per line) per collection, written by `erd export`. Every document has a string `_id`, arrays never nest more than 3 deep, and dates are Extended JSON (`{"$date": "..."}`), which MongoDB and FerretDB load as real dates.

| Collection | What it holds |
|---|---|
| entities, boundaries, quantities, events, links, loops, lore, scales | the model, generated from Go and `docs/domain-map.md` |
| units, spectrum_bands | units of measure with SI conversions; electromagnetic, acoustic and seismic bands |
| observers, observations | real data (empty for now); carried over untouched by exports |
| cold_storage | expired observations, moved there by `db/archive.js` |
| provenance | append-only change history; every export logs inserts, updates and deletes |
| erd_claude_sessions | the design conversations with Claude, one document per exchange, with timestamps and a `raw` transcript; kept in Drive only, never committed here |

Model documents carry `createdAt`, `updatedAt` and `version`. Re-exporting into the same folder compares against what is there, so unchanged documents keep their timestamps.

- `db/json-schema/` holds one schema per collection (regenerate with `python3 db/gen_schema.py`). They use only keywords MongoDB's `$jsonSchema` accepts.
- `db/indexes.json` lists the agreed indexes.
- `db/setup.js` creates collections with validators, indexes and roles: `mongosh "mongodb://localhost:27017/erd" db/setup.js`
- `db/archive.js` runs daily. It copies observations whose `expiresAt` has passed (raw readings get capture + 90 days) into `cold_storage`, confirms the copy, then deletes them and logs each move in provenance. It's used instead of a TTL index, which would delete without archiving.
- `db/build_sessions.py TRANSCRIPT_DIR OUT.jsonl` rebuilds `erd_claude_sessions` from plain-text transcripts. It keeps any `feedback` and `tags` already in OUT. Exports carry the file over untouched.
- Load data with `mongoimport --db erd --collection links --file links.jsonl` (once per collection).

Everything sticks to features [FerretDB](https://www.ferretdb.com/) (Apache 2.0, MongoDB protocol on PostgreSQL) also supports, so the project can stay fully open source.
