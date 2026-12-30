I found one use of MD5 or SHA-1 in the repository's JavaScript and TypeScript source, and it is a safe, non-cryptographic one.

- **Where:** `apps/api/src/lib/owner-id.ts`, lines 10–13. `uuidv5()` calls `createHash("sha1")` to build an RFC 4122 version 5 UUID. `normalizeOwnerId` uses that UUID to turn owner IDs that aren't valid UUIDs into UUIDs.
- **Why it is safe:** Nothing relies on the hash for security. It only produces a deterministic identifier, and no signature, authentication or integrity check depends on it.

I searched the in-scope files for `md5`, `sha1`, `sha-1`, `RSA-SHA1` and common hashing libraries, and found no other MD5 or SHA-1 use. The other hashing in the repository is SHA-256 or HMAC-SHA-256, which the question doesn't cover.

```json
{"claims": [{"component": "", "file": "apps/api/src/lib/owner-id.ts", "lines": [10, 13], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"}]}
```