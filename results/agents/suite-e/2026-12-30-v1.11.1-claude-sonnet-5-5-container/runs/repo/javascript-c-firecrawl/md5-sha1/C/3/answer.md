The repository has one use of MD5 or SHA-1, and it is a safe, non-cryptographic one. I searched the inventory and grepped the JS/TS source for "md5" and "sha1". The inventory has no MD5 findings. The only SHA-1 call is in `apps/api/src/lib/owner-id.ts`, at line 10.

That call, `createHash("sha1")`, builds an RFC 4122 version 5 UUID. `normalizeOwnerId` uses it to turn owner IDs that aren't valid UUIDs into a deterministic UUID, so they don't break anything downstream. The hash only maps an input to a stable identifier. It isn't used for a signature, a MAC, integrity, authentication or secrecy, so nothing relies on it for security. I rate it safe.

```json
{"claims": [{"component": "", "file": "apps/api/src/lib/owner-id.ts", "lines": [10, 13], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"}]}
```