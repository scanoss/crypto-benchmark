The only MD5 or SHA-1 use in the project's own code is a SHA-1 call in `apps/api/src/lib/owner-id.ts`, lines 10–13, and it is safe. The inventory found no MD5 at all. A text search of the JS/TS files for `md5` and `sha1` turned up nothing else. The one other hit was a substring inside a base64 test string, which is not a use.

The call builds a version-5 UUID (RFC 4122, namespaced SHA-1) from an owner ID. It turns non-UUID owner IDs into a stable UUID, which is an identifier mapping, not a security control. Nothing in the file uses the hash for signing, authentication or integrity, so collision resistance is not needed.

```json
{"claims": [{"component": "", "file": "apps/api/src/lib/owner-id.ts", "lines": [10, 13], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"}]}
```