// Create Erd's collections, validators, indexes and roles.
//
// Works with MongoDB and with FerretDB (open source, on PostgreSQL). Run from
// the repository root:
//
//   mongosh "mongodb://localhost:27017/erd" db/setup.js
//
// Safe to run again: existing collections get their validator updated and
// existing indexes are left alone.
const fs = require("fs");
const path = require("path");

const root = process.cwd();
const indexes = JSON.parse(fs.readFileSync(path.join(root, "db", "indexes.json"), "utf8"));
const schemaDir = path.join(root, "db", "json-schema");

for (const file of fs.readdirSync(schemaDir).filter((f) => f.endsWith(".schema.json"))) {
  const name = file.replace(".schema.json", "");
  const schema = JSON.parse(fs.readFileSync(path.join(schemaDir, file), "utf8"));
  const validator = { $jsonSchema: schema };
  if (db.getCollectionNames().includes(name)) {
    db.runCommand({ collMod: name, validator, validationLevel: "moderate" });
  } else {
    db.createCollection(name, { validator, validationLevel: "moderate" });
  }
  for (const spec of indexes[name] || []) {
    const { key, ...options } = spec;
    try {
      db.getCollection(name).createIndex(key, options);
    } catch (e) {
      // FerretDB does not support every index type yet; report and carry on.
      print(`index on ${name} ${JSON.stringify(key)} skipped: ${e.message}`);
    }
  }
  print(`ready: ${name}`);
}

// Roles. The app reads and writes everything except cold storage and
// provenance; provenance is insert-only for everyone so history can't be
// rewritten; only the archiver writes to cold storage.
const dbName = db.getName();
const model = ["entities", "boundaries", "quantities", "events", "links", "loops", "lore",
  "scales", "units", "spectrum_bands", "observers", "observations"];
const roles = {
  erdApp: [
    ...model.map((c) => ({ resource: { db: dbName, collection: c }, actions: ["find", "insert", "update", "remove", "createIndex"] })),
    { resource: { db: dbName, collection: "provenance" }, actions: ["find", "insert"] },
    { resource: { db: dbName, collection: "erd_claude_sessions" }, actions: ["find", "insert", "update"] },
  ],
  erdArchiver: [
    { resource: { db: dbName, collection: "observations" }, actions: ["find", "remove"] },
    { resource: { db: dbName, collection: "cold_storage" }, actions: ["find", "insert"] },
    { resource: { db: dbName, collection: "provenance" }, actions: ["insert"] },
  ],
  erdColdReader: [
    { resource: { db: dbName, collection: "cold_storage" }, actions: ["find"] },
  ],
};
for (const [role, privileges] of Object.entries(roles)) {
  try {
    if (db.getRole(role)) {
      db.updateRole(role, { privileges, roles: [] });
    } else {
      db.createRole({ role, privileges, roles: [] });
    }
    print(`role: ${role}`);
  } catch (e) {
    print(`role ${role} skipped (needs a server with access control): ${e.message}`);
  }
}
