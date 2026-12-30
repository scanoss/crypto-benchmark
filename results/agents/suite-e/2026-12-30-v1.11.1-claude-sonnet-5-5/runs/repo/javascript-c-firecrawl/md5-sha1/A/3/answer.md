The only direct MD5 or SHA-1 use I found in the project's own JavaScript and TypeScript is one SHA-1 call. It is safe.

- **`apps/api/src/lib/owner-id.ts`, lines 10–13:** `createHash("sha1")` builds an RFC 4122 version-5 UUID. This maps owner IDs that aren't valid UUIDs onto a UUID so later code doesn't break on them. The hash only produces a deterministic identifier. No signature, authentication or integrity check depends on it, and collision resistance isn't needed. I rated it safe.

I found no MD5 usage. The `md5` match in `scrape-image-ocr.test.ts` is part of a base64 test string, not a hash call.

`apps/api/src/lib/keyless-team.ts` line 30 calls `uuidv5` from the `uuid` package, which uses SHA-1 internally. It is not a direct hash call in this repository's code, so I did not list it as a claim. It is the same kind of identifier derivation and would also be safe.

My search for hash and HMAC calls was capped at 60 results. Every call I saw used SHA-256, but I did not read past the cap. The `md5|sha1|sha-1` search was separate and returned only the two matches above.

```json
{"claims": [{"component": "", "file": "apps/api/src/lib/owner-id.ts", "lines": [10, 13], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"}]}
```