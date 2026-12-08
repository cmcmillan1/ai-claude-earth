-- Erd database schema.
--
-- Written in portable SQL (tested against SQLite; also valid PostgreSQL).
-- For now the data lives as flat CSV files, one per table, with the same
-- name and the same column order as below. `go run ./cmd/erd export DIR`
-- regenerates them from docs/domain-map.md and the Go model.
--
-- Status values: established, speculative, theoretical.

-- Catalog -----------------------------------------------------------------

CREATE TABLE entities (
    id          TEXT PRIMARY KEY,           -- e.g. 'oceans'
    name        TEXT NOT NULL,
    description TEXT,
    position    INTEGER NOT NULL            -- order in the domain map
);

CREATE TABLE domains (
    id          TEXT PRIMARY KEY,           -- '<entity>.<domain>', e.g. 'oceans.physical-properties'
    entity_id   TEXT NOT NULL REFERENCES entities(id),
    slug        TEXT NOT NULL,              -- 'physical-properties'
    name        TEXT NOT NULL,
    status      TEXT NOT NULL CHECK (status IN ('established','speculative','theoretical')),
    position    INTEGER NOT NULL,
    UNIQUE (entity_id, slug)
);

CREATE TABLE sub_domains (
    id          TEXT PRIMARY KEY,           -- '<domain id>.<slug>' (nested items add another '.<slug>')
    domain_id   TEXT NOT NULL REFERENCES domains(id),
    parent_id   TEXT REFERENCES sub_domains(id), -- set for nested items
    name        TEXT NOT NULL,
    status      TEXT NOT NULL CHECK (status IN ('established','speculative','theoretical')),
    position    INTEGER NOT NULL
);

-- Boundaries (Transition zones) ------------------------------------------------

CREATE TABLE boundaries (
    id          TEXT PRIMARY KEY,
    name        TEXT NOT NULL,
    kind        TEXT NOT NULL CHECK (kind IN ('physical','coupling')),
    a_entity_id TEXT NOT NULL REFERENCES entities(id),
    a_domain_id TEXT REFERENCES domains(id),
    b_entity_id TEXT NOT NULL REFERENCES entities(id),
    b_domain_id TEXT REFERENCES domains(id),
    zone_domain_id TEXT REFERENCES domains(id), -- a transition-zones domain
    sharpness   TEXT CHECK (sharpness IN ('sharp','gradual')),
    moves       BOOLEAN NOT NULL
);

CREATE TABLE boundary_gradients (
    boundary_id TEXT NOT NULL REFERENCES boundaries(id),
    position    INTEGER NOT NULL,
    gradient    TEXT NOT NULL,
    PRIMARY KEY (boundary_id, position)
);

CREATE TABLE boundary_fluxes (
    boundary_id TEXT NOT NULL REFERENCES boundaries(id),
    position    INTEGER NOT NULL,
    kind        TEXT NOT NULL,              -- heat, water, matter, gas, momentum, charge, magnetic, radiation, information
    direction   TEXT NOT NULL CHECK (direction IN ('a-to-b','b-to-a','both')),
    note        TEXT,
    PRIMARY KEY (boundary_id, position)
);

-- Cause and effect -------------------------------------------------------------

CREATE TABLE quantities (
    id          TEXT PRIMARY KEY,           -- '<domain id>.<slug of quantity>'
    domain_id   TEXT NOT NULL REFERENCES domains(id),
    name        TEXT NOT NULL               -- e.g. 'surface salinity'
);

CREATE TABLE events (
    id          TEXT PRIMARY KEY,
    name        TEXT NOT NULL,
    quantity_id TEXT NOT NULL REFERENCES quantities(id),
    change      TEXT NOT NULL CHECK (change IN ('up','down'))
);

CREATE TABLE links (
    id                 TEXT PRIMARY KEY,
    cause_quantity_id  TEXT NOT NULL REFERENCES quantities(id),
    effect_quantity_id TEXT NOT NULL REFERENCES quantities(id),
    polarity    TEXT NOT NULL CHECK (polarity IN ('same','opposite')),
    strength    TEXT NOT NULL CHECK (strength IN ('weak','moderate','strong')),
    timescale   TEXT NOT NULL CHECK (timescale IN ('instant','days','years','centuries','geologic')),
    via_boundary_id TEXT REFERENCES boundaries(id),
    threshold   TEXT,
    lag         TEXT,
    duration    TEXT,
    status      TEXT NOT NULL CHECK (status IN ('established','speculative','theoretical')),
    detection   TEXT,
    note        TEXT
);

CREATE TABLE loops (
    id          TEXT PRIMARY KEY,
    name        TEXT NOT NULL,
    kind        TEXT NOT NULL CHECK (kind IN ('reinforcing','balancing')),
    note        TEXT
);

CREATE TABLE loop_links (
    loop_id     TEXT NOT NULL REFERENCES loops(id),
    position    INTEGER NOT NULL,
    link_id     TEXT NOT NULL REFERENCES links(id),
    PRIMARY KEY (loop_id, position)
);

CREATE TABLE claims (
    id          TEXT PRIMARY KEY,
    statement   TEXT NOT NULL,
    origin      TEXT NOT NULL,
    perceived   TEXT,
    verdict     TEXT NOT NULL CHECK (verdict IN ('holds','refined','overturned','debated','untested')),
    today       TEXT NOT NULL
);

CREATE TABLE claim_links (
    claim_id    TEXT NOT NULL REFERENCES claims(id),
    link_id     TEXT NOT NULL REFERENCES links(id),
    PRIMARY KEY (claim_id, link_id)
);

-- Grand observer ----------------------------------------------------------------

CREATE TABLE scales (
    id          TEXT PRIMARY KEY,           -- 'galaxy', 'solar-system', 'earth'
    name        TEXT NOT NULL,
    position    INTEGER NOT NULL UNIQUE     -- nesting order, outermost first
);

CREATE TABLE scale_tunnels (               -- the only allowed moves: adjacent levels
    from_scale_id TEXT NOT NULL REFERENCES scales(id),
    to_scale_id   TEXT NOT NULL REFERENCES scales(id),
    PRIMARY KEY (from_scale_id, to_scale_id)
);

-- Observations (empty for now: where real measurements will go) --------------

CREATE TABLE observers (
    id          TEXT PRIMARY KEY,
    name        TEXT NOT NULL,
    type        TEXT NOT NULL,              -- person, community, instrument, satellite, animal, simulated
    role        TEXT,                       -- scientist, farmer, sailor, ...
    notes       TEXT
);

CREATE TABLE observations (
    id          TEXT PRIMARY KEY,
    quantity_id TEXT NOT NULL REFERENCES quantities(id),
    observer_id TEXT REFERENCES observers(id),
    observed_at TEXT NOT NULL,              -- ISO 8601; deep-time dates may use 'Ma BP' text
    latitude    REAL,
    longitude   REAL,
    altitude_m  REAL,                       -- negative for depth
    value       REAL,
    value_text  TEXT,                       -- for non-numeric observations
    unit        TEXT,
    uncertainty REAL,
    source      TEXT,
    status      TEXT NOT NULL DEFAULT 'established'
                CHECK (status IN ('established','speculative','theoretical'))
);
