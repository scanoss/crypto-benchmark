The repository has two SHA-1 uses and no MD5 use. Both SHA-1 uses are namespaced UUIDv5 identifier derivations, and nothing relies on them for security.

- **`apps/api/src/lib/owner-id.ts`, lines 10–13:** `createHash("sha1")` builds an RFC 4122 v5 UUID. It normalizes non-UUID owner IDs into a deterministic identifier, so the hash is not used for security. I rate it safe.
- **`apps/api/src/lib/keyless-team.ts`, line 30:** `uuidv5(teamId, ...)` from the `uuid` package maps a keyless team ID to a deterministic UUID. It uses SHA-1 internally, but the hash only keeps rows per-IP-distinct, so I rate it safe. I didn't open the `uuid` package source. The SHA-1 here comes from how UUIDv5 is defined.

I searched for `md5`, `sha1`/`sha-1` and `uuidv5`. All other hashing in the repository uses SHA-256 or HMAC-SHA256.

```json
{"claims": [
{"component": "", "file": "apps/api/src/lib/owner-id.ts", "lines": [10, 13], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"},
{"component": "", "file": "apps/api/src/lib/keyless-team.ts", "lines": [30, 30], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"}
]}
```