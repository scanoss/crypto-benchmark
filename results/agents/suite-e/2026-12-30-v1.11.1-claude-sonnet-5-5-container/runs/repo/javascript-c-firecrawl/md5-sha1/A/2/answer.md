I found two places that use SHA-1 and none that use MD5. Both are UUIDv5 derivations, and I judged both safe. The search covered `createHash`, `createHmac`, `subtle.digest`, string literals naming md5 or sha1, and uuid v5 calls. All other hashes in the repo are SHA-256 or HMAC-SHA-256.

- **`apps/api/src/lib/owner-id.ts`, lines 10–13:** `createHash("sha1")` implements RFC 4122 UUIDv5. It turns a non-UUID owner ID into a deterministic UUID, so the hash only normalizes an identifier. Nothing relies on it for integrity or authentication, so this is safe.
- **`apps/api/src/lib/keyless-team.ts`, line 30:** `uuidv5(...)` from the `uuid` package, which hashes with SHA-1 internally. It maps `preview_keyless_<ip>` team IDs to stable UUIDs for a UUID column. The IDs are derived from public values, not secrets. The code comment says the mapping keeps rows distinct per IP, so ownership checks still isolate keyless users. That only needs the IDs to be distinct, not collision-resistant against an attacker. I judged it safe, though it is the closer call of the two.

```json
{"claims": [
{"component": "", "file": "apps/api/src/lib/owner-id.ts", "lines": [10, 13], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"},
{"component": "", "file": "apps/api/src/lib/keyless-team.ts", "lines": [30, 30], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"}
]}
```