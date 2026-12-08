"""Build the erd_claude_sessions collection from conversation transcripts.

The transcripts are plain text files, one message per block:

    === <message id> | <ISO 8601 time, UTC> | <speaker>[ [project chat]]
    message text, any number of lines

Speakers are "Chris" or "Claude". Checklist and tool-activity entries are
left out of the transcripts; only what was said is kept.

Messages are grouped into exchanges: one or more messages from Chris and
every Claude reply up to his next message. Exchanges are grouped into
sessions wherever the conversation paused for SESSION_GAP or longer.

    python3 db/build_sessions.py TRANSCRIPT_DIR OUT.jsonl

The transcripts and the output hold the full dialogue, so they live in the
Drive "Erd data" folder and project files, not in this public repository.
"""
import datetime as dt
import json
import pathlib
import re
import sys

SESSION_GAP = dt.timedelta(minutes=25)

# Topic of the conversation, by the time it started (UTC). The last entry
# whose start is at or before an exchange names its topic.
TOPICS = [
    ("2026-12-08T20:05:00Z", "kickoff: what Erd is"),
    ("2026-12-08T20:23:00Z", "domain map: entities and sub-domains"),
    ("2026-12-08T20:50:00Z", "Go model: catalog, boundaries, grand observer"),
    ("2026-12-08T20:59:00Z", "cause and effect: links, trace, lineage"),
    ("2026-12-08T21:13:00Z", "database: flat files, Drive, JSON"),
    ("2026-12-08T21:21:00Z", "schema review: indexes and time to live"),
    ("2026-12-08T21:41:00Z", "build, release branch V1 and PR"),
    ("2026-12-08T22:31:00Z", "session notes collection"),
]

HEAD = re.compile(r"^=== (\S+) \| (\S+) \| (Chris|Claude)( \[project chat\])?\s*$")


def parse_time(s):
    return dt.datetime.fromisoformat(s.replace("Z", "+00:00"))


def iso(t):
    return t.astimezone(dt.timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")


def date(t):
    return {"$date": iso(t)}


def read_messages(src):
    msgs, cur = {}, None
    for f in sorted(pathlib.Path(src).glob("*.txt")):
        for line in f.read_text().splitlines():
            m = HEAD.match(line)
            if m:
                cur = {"id": m[1], "at": parse_time(m[2]), "speaker": m[3],
                       "channel": "project chat" if m[4] else "thread", "lines": []}
                msgs[cur["id"]] = cur
            elif cur is not None:
                cur["lines"].append(line)
    out = []
    for m in msgs.values():
        m["text"] = "\n".join(m.pop("lines")).strip()
        out.append(m)
    return sorted(out, key=lambda m: (m["at"], m["id"]))


def group(msgs):
    exchanges = []
    for m in msgs:
        starts_new = (not exchanges
                      or (m["speaker"] == "Chris" and exchanges[-1][-1]["speaker"] == "Claude"))
        if starts_new:
            exchanges.append([m])
        else:
            exchanges[-1].append(m)
    return exchanges


def topic(t):
    name = TOPICS[0][1]
    for start, label in TOPICS:
        if parse_time(start) <= t:
            name = label
    return name


def build(msgs, now):
    docs, session, last = [], 0, None
    for seq, ex in enumerate(group(msgs), 1):
        start, end = ex[0]["at"], ex[-1]["at"]
        if last is None or start - last >= SESSION_GAP:
            session += 1
        last = end
        said = lambda who: "\n\n".join(m["text"] for m in ex if m["speaker"] == who)
        docs.append({
            "_id": ex[0]["id"],
            "seq": seq,
            "session": f"{start:%Y-%m-%d}-s{session}",
            "topic": topic(start),
            "startedAt": date(start),
            "endedAt": date(end),
            "durationS": int((end - start).total_seconds()),
            "prompt": said("Chris"),
            "response": said("Claude"),
            "messages": [{"id": m["id"], "at": date(m["at"]), "speaker": m["speaker"],
                          "channel": m["channel"], "text": m["text"]} for m in ex],
            "raw": "\n\n".join(f"[{iso(m['at'])}] {m['speaker']}"
                               f"{' (project chat)' if m['channel'] == 'project chat' else ''}:\n{m['text']}"
                               for m in ex),
            "tags": [],
            "createdAt": date(now),
            "updatedAt": date(now),
        })
    return docs


def main():
    src, out = sys.argv[1], pathlib.Path(sys.argv[2])
    now = dt.datetime.now(dt.timezone.utc).replace(microsecond=0)
    old = {}
    if out.exists():
        for l in out.read_text().splitlines():
            if l.strip():
                d = json.loads(l)
                old[d["_id"]] = d
    docs = build(read_messages(src), now)
    for d in docs:
        # Keep Chris's feedback and tags, and the original createdAt, across rebuilds.
        prev = old.get(d["_id"])
        if prev:
            if "feedback" in prev:
                d["feedback"] = prev["feedback"]
            d["tags"], d["createdAt"] = prev.get("tags", []), prev["createdAt"]
            same = {k: v for k, v in prev.items() if k != "updatedAt"} == {k: v for k, v in d.items() if k != "updatedAt"}
            if same:
                d["updatedAt"] = prev["updatedAt"]
    out.write_text("".join(json.dumps(d, ensure_ascii=False) + "\n" for d in docs))
    msgs = sum(len(d["messages"]) for d in docs)
    print(f"wrote {len(docs)} exchanges ({msgs} messages, {len({d['session'] for d in docs})} sessions) to {out}")


if __name__ == "__main__":
    main()
