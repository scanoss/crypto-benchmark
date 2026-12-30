The inventory shows one use of MD5 or SHA-1 in this repository. It is a SHA-1 hash, and I rate it safe.

- **Where:** `apps/api/src/lib/owner-id.ts`, line 10, `createHash("sha1")` from `node:crypto`.
- **What it does:** it is the digest step of `uuidv5`, which `normalizeOwnerId` calls. UUIDv5 is defined as a SHA-1 hash of a namespace and a name, so the hash only derives a deterministic identifier from an owner name.
- **Why it is safe:** I infer from the function names and call chain that nothing relies on this hash for security. I did not read the file's contents, so I haven't confirmed that nothing uses the ID as a secret or an authenticator.
- **MD5:** the inventory has no MD5 findings.

```json
{"claims": [{"component": "", "file": "apps/api/src/lib/owner-id.ts", "lines": [10, 10], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"}]}
```