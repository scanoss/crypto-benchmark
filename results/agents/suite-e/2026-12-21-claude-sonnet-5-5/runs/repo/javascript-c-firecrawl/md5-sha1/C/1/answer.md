The repository has one use of SHA-1 and none of MD5. It is a safe, non-cryptographic use.

- **Where:** `apps/api/src/lib/owner-id.ts`, lines 10–13. `uuidv5` calls `createHash("sha1")` to build an RFC 4122 version 5 UUID.
- **What it does:** `normalizeOwnerId` uses it to turn an owner ID that isn't already a UUID into a deterministic UUID. The comment on the function says this is to avoid breakage.
- **Why it's safe:** The hash only derives an identifier. Nothing in the code uses it for a signature, authentication or integrity check, so collision resistance isn't relied on for security.

The inventory search returned no MD5 findings. A text search of the JS/TS files found only one other "md5" match, which is part of a base64 string in a test file and not a hash call.

```json
{"claims": [{"component": "", "file": "apps/api/src/lib/owner-id.ts", "lines": [10, 13], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"}]}
```