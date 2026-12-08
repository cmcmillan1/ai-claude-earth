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
go run ./cmd/erd export DIR        # every collection as a JSON Lines file
python3 db/verify_json.py DIR      # check documents against db/json-schema and all references
go run ./cmd/erd export-csv DIR    # the SQL tables as CSV (relational option)
python3 db/verify.py DIR           # load schema.sql + CSVs into SQLite and check keys
```

## Database

For now the data lives as flat JSON files in Google Drive, one JSON Lines file (one document per line) per collection, exported with `erd export`. Every document has a string `_id`, and arrays are never nested more than 3 deep.

- `db/json-schema/` has a JSON Schema per collection. They avoid `$ref` and `$schema` so they work as MongoDB `$jsonSchema` validators too.
- Load into MongoDB with `mongoimport --db erd --collection links --file links.jsonl` (repeat per collection). The same files load into PostgreSQL `jsonb`, DuckDB `read_json`, SQLite JSON1, CouchDB and others.
- `db/schema.sql` is the relational version of the same model, with `erd export-csv` for its data.
