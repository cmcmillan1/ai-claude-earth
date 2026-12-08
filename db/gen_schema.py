"""Generate db/json-schema/<collection>.schema.json.

The schemas use only keywords MongoDB's $jsonSchema accepts (no $ref,
$schema or format), so db/setup.js can install them as collection
validators. Date fields are left untyped: in the JSON Lines files they are
Extended JSON {"$date": ...} objects, and in a database they are real dates.

    python3 db/gen_schema.py
"""
import json
import pathlib

OUT = pathlib.Path(__file__).parent / "json-schema"


def S(**k):
    return {"type": "string", **k}


NUM = {"type": "number"}
BOOL = {"type": "boolean"}
DATE = {"description": "date: Extended JSON {\"$date\": \"ISO 8601\"} in files, a BSON date in the database"}
STATUS = S(enum=["established", "speculative", "theoretical", "overturned"])
STRS = {"type": "array", "items": S()}


def obj(req, props):
    return {"type": "object", "required": req, "properties": props, "additionalProperties": False}


def arr(items):
    return {"type": "array", "items": items}


def model(req, props):
    """A collection generated from the model: adds timestamps and version."""
    props = {"_id": S(), **props, "createdAt": DATE, "updatedAt": DATE, "version": NUM}
    return obj(["_id", *req, "createdAt", "updatedAt", "version"], props)


item = obj(["id", "name", "status"], {"id": S(), "name": S(), "status": STATUS})
sub = obj(["id", "name", "status"], {"id": S(), "name": S(), "status": STATUS, "items": arr(item)})
dom = obj(["id", "slug", "name", "status", "subDomains"],
          {"id": S(), "slug": S(), "name": S(), "status": STATUS, "subDomains": arr(sub)})
ep = obj(["entity"], {"entity": S(), "domain": S()})
flux = obj(["kind", "direction"], {
    "kind": S(enum=["heat", "water", "matter", "gas", "momentum", "charge", "magnetic", "radiation", "information"]),
    "direction": S(enum=["a-to-b", "b-to-a", "both"]), "note": S()})
rng = obj(["min", "max"], {"min": NUM, "max": NUM})

schemas = {
    "entities": model(["name", "position", "domains"],
                      {"name": S(), "description": S(), "position": NUM, "domains": arr(dom)}),
    "boundaries": model(["name", "kind", "a", "b", "moves", "gradients", "fluxes"], {
        "name": S(), "kind": S(enum=["physical", "coupling"]), "a": ep, "b": ep, "zone": S(),
        "sharpness": S(enum=["sharp", "gradual"]), "moves": BOOL, "gradients": STRS, "fluxes": arr(flux)}),
    "quantities": model(["entity", "domain", "name", "unit"],
                        {"entity": S(), "domain": S(), "name": S(), "unit": S(description="units._id")}),
    "events": model(["name", "quantity", "change"],
                    {"name": S(), "quantity": S(), "change": S(enum=["up", "down"])}),
    "links": model(["cause", "effect", "polarity", "strength", "timescale", "status"], {
        "cause": S(), "effect": S(), "polarity": S(enum=["same", "opposite"]),
        "strength": S(enum=["weak", "moderate", "strong"]),
        "timescale": S(enum=["instant", "days", "years", "centuries", "geologic"]),
        "via": S(), "threshold": S(), "lag": S(), "duration": S(), "status": STATUS, "detection": S(), "note": S()}),
    "loops": model(["name", "kind", "links"],
                   {"name": S(), "kind": S(enum=["reinforcing", "balancing"]), "links": STRS, "note": S()}),
    "lore": model(["statement", "origin", "verdict", "today", "links"], {
        "statement": S(), "origin": S(), "originYear": NUM, "perceived": S(),
        "verdict": S(enum=["holds", "refined", "overturned", "debated", "untested"]), "today": S(), "links": STRS}),
    "scales": model(["name", "position", "tunnelsTo"], {"name": S(), "position": NUM, "tunnelsTo": STRS}),
    "units": model(["symbol", "name", "kind", "system", "siUnit", "scale", "entities", "aliases"], {
        "symbol": S(), "name": S(), "kind": S(),
        "system": S(enum=["si-base", "si-derived", "si-prefixed", "accepted", "cgs", "imperial", "domain"]),
        "siUnit": S(), "toSI": obj(["factor"], {"factor": NUM, "offset": NUM}),
        "scale": S(enum=["linear", "log10", "log2", "ordinal"]), "entities": STRS, "aliases": STRS, "note": S()}),
    "spectrum_bands": model(["name", "spectrum", "frequencyHz", "periodS", "uses", "entities", "status"], {
        "name": S(), "spectrum": S(enum=["electromagnetic", "acoustic", "seismic"]), "parent": S(),
        "frequencyHz": rng, "wavelengthM": rng, "energyEV": rng, "periodS": rng,
        "penetration": S(), "uses": STRS, "entities": STRS, "status": STATUS}),

    # Data collections.
    "observers": obj(["_id", "name", "type", "active", "createdAt", "updatedAt"], {
        "_id": S(), "name": S(),
        "type": S(enum=["person", "community", "instrument", "satellite", "animal", "simulated"]),
        "role": S(), "notes": S(), "active": BOOL, "activeFrom": DATE, "activeUntil": DATE,
        "createdAt": DATE, "updatedAt": DATE}),
    "observations": obj(["_id", "quantity", "status", "createdAt", "updatedAt"], {
        "_id": S(), "quantity": S(description="quantities._id"), "observer": S(description="observers._id"),
        "observedAt": DATE,
        "yearsBP": {"type": "number", "description": "years before 1950, for deep time"},
        "location": obj(["type", "coordinates"], {"type": S(enum=["Point"]),
                                                  "coordinates": {"type": "array", "items": NUM, "minItems": 2, "maxItems": 2,
                                                                  "description": "[longitude, latitude]"}}),
        "altitudeM": {"type": "number", "description": "metres; negative for depth"},
        "value": NUM, "valueText": S(), "unit": S(description="units._id"), "uncertainty": NUM,
        "source": S(), "status": STATUS,
        "expiresAt": {**DATE, "description": "when the archiver moves this to cold_storage; absent = keep forever"},
        "createdAt": DATE, "updatedAt": DATE}),
    "cold_storage": obj(["_id", "sourceCollection", "archivedAt", "doc"], {
        "_id": S(description="'<sourceCollection>:<original _id>'"), "sourceCollection": S(),
        "archivedAt": DATE, "doc": {"type": "object", "description": "the original document, whole"}}),
    "erd_claude_sessions": obj(["_id", "seq", "session", "topic", "startedAt", "endedAt", "prompt", "response",
                                 "messages", "raw", "createdAt", "updatedAt"], {
        "_id": S(description="id of the exchange's first message"),
        "seq": NUM, "session": S(description="'<date>-s<n>'; a new session starts after a 25-minute pause"),
        "topic": S(), "startedAt": DATE, "endedAt": DATE, "durationS": NUM,
        "prompt": S(description="what Chris said in this exchange"),
        "response": S(description="what Claude said back"),
        "messages": arr(obj(["id", "at", "speaker", "channel", "text"], {
            "id": S(), "at": DATE, "speaker": S(enum=["Chris", "Claude"]),
            "channel": S(enum=["thread", "project chat"]), "text": S()})),
        "raw": S(description="the whole exchange as one transcript, '[time] Speaker:' before each message"),
        "feedback": S(description="Chris's notes on this exchange; kept across rebuilds"),
        "tags": STRS, "createdAt": DATE, "updatedAt": DATE}),
    "provenance": obj(["_id", "at", "collection", "docId", "op", "actor", "source", "changes"], {
        "_id": S(), "at": DATE, "collection": S(), "docId": S(),
        "op": S(enum=["insert", "update", "delete", "archive", "restore"]),
        "actor": obj(["type", "name"], {"type": S(enum=["person", "agent", "job", "import"]), "name": S()}),
        "source": obj(["kind"], {"kind": S(), "ref": S()}),
        "reason": S(),
        "changes": arr(obj(["path", "before", "after"], {"path": S(), "before": S(), "after": S()})),
        "version": NUM, "batch": S()}),
}

OUT.mkdir(exist_ok=True)
for name, sch in schemas.items():
    (OUT / f"{name}.schema.json").write_text(json.dumps({"title": name, **sch}, indent=2, ensure_ascii=False) + "\n")
print(f"wrote {len(schemas)} schemas")
