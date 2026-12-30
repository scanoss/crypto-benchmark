The repository uses SHA-1 in one place and MD5 in none. That one use is safe. I searched the scanner inventory for MD5 and SHA-1, then grepped the JS/TS source for `createHash`/`createHmac` with `md5` or `sha1`. Both searches agree.

- **SHA-1, `apps/api/src/lib/owner-id.ts` line 10:** `createHash("sha1")` builds a UUIDv5 (RFC 4122 namespaced SHA-1). `normalizeOwnerId` uses it to turn owner IDs that aren't valid UUIDs into stable UUIDs. The hash only produces a deterministic identifier, and nothing relies on it for collision resistance, authentication or integrity. I rated it safe.

```json
{"claims": [{"component": "", "file": "apps/api/src/lib/owner-id.ts", "lines": [10, 13], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"}]}
```