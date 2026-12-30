I found one use of MD5 or SHA-1 in the repository's own JavaScript and TypeScript source. It is a safe, non-cryptographic use. I found no MD5 use. I searched with Grep for `md5`, `sha1`, `sha-1` and `createHash` across the project's source files. A Bash grep was denied, so I didn't run a second pass with that tool.

- **`apps/api/src/lib/owner-id.ts`, lines 10–13:** `createHash("sha1")` implements a version-5 UUID (RFC 4122). It hashes a fixed namespace plus the owner ID and uses the first 16 bytes to build a deterministic UUID. This normalizes owner IDs that are not already UUIDs. Nothing relies on the hash for security, such as authentication, integrity or collision resistance, so I marked it safe.

Every other hash in the repository uses SHA-256 or HMAC-SHA-256, so none of them is in scope for this question.

```json
{"claims": [{"component": "", "file": "apps/api/src/lib/owner-id.ts", "lines": [10, 13], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"}]}
```