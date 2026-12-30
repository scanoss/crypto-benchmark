I found one use of MD5 or SHA-1 in the repository, and it is safe. There is no MD5 anywhere. The inventory scan returned nothing for MD5, and a text search of the JS/TS files found only this SHA-1 call.

- **Where:** `apps/api/src/lib/owner-id.ts`, lines 10–13, in `uuidv5()`. It calls `createHash("sha1")`.
- **What it does:** it builds a version-5 UUID, which the RFC defines as a namespaced SHA-1 hash. `normalizeOwnerId` uses it to turn owner IDs that aren't valid UUIDs into stable UUIDs, "to avoid breakage". It is only an identifier derivation.
- **Why it is safe:** nothing relies on the hash for security. It isn't used for a signature, a MAC, authentication or integrity, and collision resistance isn't needed. The result is only a deterministic ID. The code says it matches the `uuid` package's `v5()`, so changing the hash would change the IDs.

```json
{"claims": [{"component": "", "file": "apps/api/src/lib/owner-id.ts", "lines": [10, 13], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"}]}
```