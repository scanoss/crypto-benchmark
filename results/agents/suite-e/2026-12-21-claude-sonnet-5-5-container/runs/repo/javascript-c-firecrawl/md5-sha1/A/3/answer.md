I found two places that use SHA-1, and none that use MD5. Both are safe, non-cryptographic uses.

- **`apps/api/src/lib/owner-id.ts`, lines 10–13:** `createHash("sha1")` builds a name-based UUIDv5 for owner IDs that are not already UUIDs. The hash only produces a deterministic identifier, so nothing relies on it for security. This is safe.
- **`apps/api/src/lib/keyless-team.ts`, line 30:** the `uuid` package's `v5()` is called, and UUIDv5 is defined as SHA-1. It maps a team ID to a deterministic UUID for analytics rows, not for security. This is safe. I did not read this file beyond the call and its comments. I counted the call because it hashes with SHA-1 even though it never names the algorithm.

The other hash and HMAC calls I saw all use SHA-256. The MD5 matches in the case-insensitive search were base64 text in a test fixture, not hash calls. The broader `createHash` and `createHmac` search was cut off at 60 results. The search for MD5 and SHA-1 names was not cut off and covers the whole repository. A `createHash` call that picks MD5 or SHA-1 from a variable would not have shown up, and I did not look for one.

```json
{"claims": [
{"component": "", "file": "apps/api/src/lib/owner-id.ts", "lines": [10, 13], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"},
{"component": "", "file": "apps/api/src/lib/keyless-team.ts", "lines": [30, 30], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"}
]}
```