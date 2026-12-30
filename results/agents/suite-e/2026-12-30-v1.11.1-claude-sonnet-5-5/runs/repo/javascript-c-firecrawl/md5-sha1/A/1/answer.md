I found one place where the repository calls SHA-1, and it is a safe, non-cryptographic use. The search found no MD5 calls.

- **`apps/api/src/lib/owner-id.ts`, lines 10–13:** a hand-written UUID v5 (RFC 4122, which is defined as namespaced SHA-1) calls `createHash("sha1")`. It turns a non-UUID owner ID into a deterministic UUID, so the hash is only an identifier-derivation function. No signature, MAC, authentication or integrity check depends on it, so I marked it safe.

I also considered `apps/api/src/lib/keyless-team.ts`, line 30, which calls the `uuid` package's `v5()`. That is SHA-1 inside the dependency, but I couldn't read the file to check the call. I left it out of the claims because I haven't seen it.

I ran a case-insensitive search for "md5" and "sha1" across the project's JS and TS files. The only other hit was a base64 string in a test file, not a call. All the other hash and HMAC calls I saw use SHA-256. I couldn't run a final check for `createHash` calls with a non-literal algorithm name, because shell access was denied.

```json
{"claims": [{"component": "", "file": "apps/api/src/lib/owner-id.ts", "lines": [10, 13], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"}]}
```