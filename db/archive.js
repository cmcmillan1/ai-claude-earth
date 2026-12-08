// Move expired observations into cold storage. Run daily, e.g. from cron:
//
//   mongosh "mongodb://archiver@localhost:27017/erd" db/archive.js
//
// Each batch is copied to cold_storage first and only deleted from
// observations once the copy is confirmed, so nothing is lost if the job
// stops part way. Every move is recorded in provenance. Uses only plain
// find/insert/delete, so it runs the same on MongoDB and FerretDB.
const BATCH = 1000;
const now = new Date();
const batchId = "archive-" + now.toISOString().replace(/[-:.]/g, "");
let moved = 0;
let seq = 0;

for (;;) {
  const docs = db.observations
    .find({ expiresAt: { $lte: now } })
    .sort({ expiresAt: 1 })
    .limit(BATCH)
    .toArray();
  if (docs.length === 0) break;

  const archived = docs.map((d) => ({
    _id: `observations:${d._id}`,
    sourceCollection: "observations",
    archivedAt: now,
    doc: d,
  }));
  try {
    db.cold_storage.insertMany(archived, { ordered: false });
  } catch (e) {
    // Duplicate keys mean an earlier run copied these already; anything
    // else stops the job before deleting.
    if (!String(e.message).includes("E11000")) throw e;
  }

  const ids = docs.map((d) => d._id);
  const confirmed = db.cold_storage
    .find({ _id: { $in: ids.map((id) => `observations:${id}`) } }, { _id: 1 })
    .toArray()
    .map((d) => d._id.slice("observations:".length));
  if (confirmed.length !== ids.length) {
    throw new Error(`only ${confirmed.length} of ${ids.length} copies confirmed; not deleting`);
  }

  db.provenance.insertMany(
    confirmed.map((id) => ({
      _id: `${batchId}-${String(++seq).padStart(6, "0")}`,
      at: now,
      collection: "observations",
      docId: id,
      op: "archive",
      actor: { type: "job", name: "db/archive.js" },
      source: { kind: "job", ref: batchId },
      reason: "expiresAt passed",
      changes: [],
      batch: batchId,
    }))
  );
  db.observations.deleteMany({ _id: { $in: confirmed } });
  moved += confirmed.length;
}
print(`archived ${moved} observations (batch ${batchId})`);
