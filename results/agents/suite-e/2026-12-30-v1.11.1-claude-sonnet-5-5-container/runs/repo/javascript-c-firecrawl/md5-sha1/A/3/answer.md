The repository uses SHA-1 in two places. I found no MD5 calls. Both SHA-1 uses are safe, because nothing relies on the hash for security. I searched all JS/TS source for `createHash("md5"|"sha1")`, `digest("SHA-1")`, `md5(`, `sha1(` and the `uuid` package's `v5`.

1. **`apps/api/src/lib/owner-id.ts`, lines 10–13:** `createHash("sha1")` implements a UUIDv5. It maps owner IDs that aren't UUIDs to a deterministic UUID, "to avoid breakage". It is an identifier-normalization step, not an integrity or authentication check, so I marked it safe.
2. **`apps/api/src/lib/keyless-team.ts`, line 30:** `uuidv5(...)` from the `uuid` package hashes with SHA-1 internally. It derives a stable per-keyless-team UUID so the IDs fit a UUID column. The code comment says it keeps rows distinct per IP, and it describes ownership checks that isolate keyless users. Those checks depend on the IDs being distinct, not on the hash resisting collisions or preimage attacks. I marked it safe, but I judged this from the code and its comments. I did not trace the ownership checks themselves.

```json
{"claims": [
{"component": "", "file": "apps/api/src/lib/owner-id.ts", "lines": [10, 13], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"},
{"component": "", "file": "apps/api/src/lib/keyless-team.ts", "lines": [30, 30], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"}
]}
```