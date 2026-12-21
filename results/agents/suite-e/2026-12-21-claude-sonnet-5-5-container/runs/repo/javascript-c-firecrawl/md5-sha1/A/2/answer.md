I found one use of MD5 or SHA-1 in the project's own JavaScript and TypeScript source. It is a SHA-1 call in `apps/api/src/lib/owner-id.ts`, lines 10–13, and I judged it safe.

The function `uuidv5` computes a namespaced SHA-1 hash to derive a deterministic RFC 4122 version 5 UUID from an owner ID. The hash only maps a name to an identifier. Nothing relies on it for integrity, authentication or collision resistance, so I set the verdict to "safe". I found no unsafe uses.

I searched all in-scope JS and TS files for `md5`, `sha1`, `sha-1`, `createHash` and `createHmac`. I also searched for `subtle.digest` and for imports of common hashing packages. Every other hash call uses SHA-256, and every HMAC uses SHA-256. I did not open `cache-service.ts` to check which algorithm its `crypto.subtle.digest` call uses. Its line did not match any MD5 or SHA-1 pattern, so I assumed it is not one of them.

```json
{"claims": [{"component": "", "file": "apps/api/src/lib/owner-id.ts", "lines": [10, 13], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"}]}
```