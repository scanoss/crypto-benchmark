I found one use of MD5 or SHA-1 in the project's own JavaScript and TypeScript. It is safe.

- **`apps/api/src/lib/owner-id.ts`, lines 10–13:** `createHash("sha1")` builds a namespaced UUIDv5 (RFC 4122) from an owner ID. The code does this by hand so it matches the `uuid` package's `v5()`. It only turns non-UUID owner IDs into a stable UUID, so nothing relies on the hash for security. I marked it safe.

I searched for `md5`, `sha1`, `sha-1`, `createHash`, `createHmac`, `subtle.digest` and `uuidv5`. Every other hash call uses SHA-256, and every `createHmac` call uses SHA-256. I did not report those.

`apps/api/src/lib/keyless-team.ts` imports `v5` from the `uuid` package and calls `uuidv5` at line 30. That call is SHA-1 inside a dependency, and I didn't read the dependency's code, so I did not claim it.

```json
{"claims": [{"component": "", "file": "apps/api/src/lib/owner-id.ts", "lines": [10, 13], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"}]}
```