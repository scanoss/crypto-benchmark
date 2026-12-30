This repository uses SHA-1 in two places and MD5 in none. Both SHA-1 uses build name-based UUIDv5 identifiers. Everything else I found is SHA-256 or HMAC-SHA-256, which are outside your question.

- **`apps/api/src/lib/owner-id.ts`, lines 10–13:** a hand-written UUIDv5 computes `createHash("sha1")` over a namespace and an owner ID. It turns non-UUID owner IDs into UUIDs. Nothing relies on it for security, so I marked it safe.
- **`apps/api/src/lib/keyless-team.ts`, line 30:** `uuidv5(teamId, …)` from the `uuid` package hashes with SHA-1 internally. It maps each keyless identifier to a deterministic UUID so rows stay distinct per IP. It is an identifier derivation, not a security control, so I marked it safe. I only saw the call site, not the library code, and I read the comments and the call rather than the whole file.

```json
{"claims": [
{"component": "", "file": "apps/api/src/lib/owner-id.ts", "lines": [10, 13], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"},
{"component": "", "file": "apps/api/src/lib/keyless-team.ts", "lines": [30, 30], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"}
]}
```