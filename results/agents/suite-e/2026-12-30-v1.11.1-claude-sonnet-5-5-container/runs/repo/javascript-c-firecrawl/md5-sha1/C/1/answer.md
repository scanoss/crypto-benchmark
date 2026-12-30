The repository has one use of MD5 or SHA-1, and it is a safe one. There is no MD5 anywhere. The inventory has no MD5 findings, and a grep of the JS/TS source found none either.

The single use is SHA-1 in `apps/api/src/lib/owner-id.ts`, line 10. `uuidv5` calls `createHash("sha1")` to build an RFC 4122 version 5 UUID. `normalizeOwnerId` uses it to turn owner IDs that aren't valid UUIDs into a stable UUID. The hash is only a deterministic name-to-ID mapping, in the same way the `uuid` package's `v5()` works. Nothing signs, authenticates or verifies against it, so I rated it safe.

```json
{"claims": [{"component": "", "file": "apps/api/src/lib/owner-id.ts", "lines": [10, 13], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"}]}
```