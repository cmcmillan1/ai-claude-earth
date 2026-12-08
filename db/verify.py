"""Load db/schema.sql and a folder of exported CSVs into an in-memory SQLite
database, then check every foreign key and CHECK constraint.

    go run ./cmd/erd export /tmp/erd-data
    python3 db/verify.py /tmp/erd-data
"""
import csv
import pathlib
import sqlite3
import sys

here = pathlib.Path(__file__).parent
data = pathlib.Path(sys.argv[1])
db = sqlite3.connect(":memory:")
db.execute("PRAGMA foreign_keys = OFF")  # load in any order, check at the end
db.executescript((here / "schema.sql").read_text())

tables = [r[0] for r in db.execute("SELECT name FROM sqlite_master WHERE type='table'")]
for t in tables:
    path = data / f"{t}.csv"
    with path.open(newline="") as f:
        rows = list(csv.reader(f))
    header, body = rows[0], rows[1:]
    cols = [r[1] for r in db.execute(f"PRAGMA table_info({t})")]
    if header != cols:
        sys.exit(f"{t}: CSV columns {header} != schema {cols}")
    marks = ",".join("?" * len(cols))
    db.executemany(
        f"INSERT INTO {t} VALUES ({marks})",
        [[None if v == "" else v for v in r] for r in body],
    )
    print(f"{t:20} {len(body):4} rows")

bad = db.execute("PRAGMA foreign_key_check").fetchall()
if bad:
    sys.exit(f"foreign key problems: {bad[:10]}")
print("schema and data agree; all foreign keys resolve")
