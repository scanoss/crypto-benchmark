The repository has one use of MD5 or SHA-1, and it is a safe, non-cryptographic one. The inventory found no MD5 at all. A text search of the JS/TS files for "md5" and "sha1" turned up only this call and an unrelated base64 string in a test.

The use is in `apps/api/src/lib/owner-id.ts`, lines 10–13. `uuidv5` calls `createHash("sha1")` to build an RFC 4122 version-5 UUID, which is a namespaced SHA-1 hash. It exists so that owner IDs that are not valid UUIDs get a stable UUID form (`normalizeOwnerId`). The hash is only an identifier-derivation step. It is not used for signatures, integrity checks, authentication or secrecy, so nothing relies on its collision resistance for security.

```json
{"claims": [{"component": "", "file": "apps/api/src/lib/owner-id.ts", "lines": [10, 13], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"}]}
```