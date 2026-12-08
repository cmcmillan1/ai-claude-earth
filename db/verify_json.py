"""Check exported JSON Lines files against db/json-schema and check that every
reference between collections resolves.

    go run ./cmd/erd export /tmp/erd-json
    python3 db/verify_json.py /tmp/erd-json
"""
import json
import pathlib
import sys

import jsonschema

here = pathlib.Path(__file__).parent
data = pathlib.Path(sys.argv[1])
docs, problems = {}, []
for sf in sorted((here / "json-schema").glob("*.schema.json")):
    name = sf.name.removesuffix(".schema.json")
    schema = json.loads(sf.read_text())
    lines = (data / f"{name}.jsonl").read_text().splitlines()
    docs[name] = [json.loads(l) for l in lines if l.strip()]
    for d in docs[name]:
        for err in jsonschema.Draft7Validator(schema).iter_errors(d):
            problems.append(f"{name}/{d.get('_id')}: {err.message}")
    print(f"{name:15} {len(docs[name]):4} documents")

ids = {n: {d["_id"] for d in ds} for n, ds in docs.items()}
domains = {dom["id"] for e in docs["entities"] for dom in e["domains"]}
def need(ok, msg):
    if not ok:
        problems.append(msg)
for b in docs["boundaries"]:
    for side in ("a", "b"):
        need(b[side]["entity"] in ids["entities"], f"boundary {b['_id']}: bad entity")
        need(b[side].get("domain", next(iter(domains))) in domains, f"boundary {b['_id']}: bad domain")
    need(b.get("zone", next(iter(domains))) in domains, f"boundary {b['_id']}: bad zone")
for q in docs["quantities"]:
    need(q["domain"] in domains, f"quantity {q['_id']}: bad domain")
for e in docs["events"]:
    need(e["quantity"] in ids["quantities"], f"event {e['_id']}: bad quantity")
for l in docs["links"]:
    need(l["cause"] in ids["quantities"] and l["effect"] in ids["quantities"], f"link {l['_id']}: bad quantity")
    need(l.get("via", next(iter(ids["boundaries"]))) in ids["boundaries"], f"link {l['_id']}: bad boundary")
for coll in ("loops", "claims"):
    for d in docs[coll]:
        need(all(x in ids["links"] for x in d["links"]), f"{coll} {d['_id']}: bad link")
for s in docs["scales"]:
    need(all(x in ids["scales"] for x in s["tunnelsTo"]), f"scale {s['_id']}: bad tunnel")
for o in docs["observations"]:
    need(o["quantity"] in ids["quantities"], f"observation {o['_id']}: bad quantity")

if problems:
    sys.exit("\n".join(problems[:20]))
print("every document matches its schema and every reference resolves")
