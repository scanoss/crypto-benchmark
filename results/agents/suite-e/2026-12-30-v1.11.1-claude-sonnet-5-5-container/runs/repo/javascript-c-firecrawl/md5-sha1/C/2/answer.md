The repository uses SHA-1 in one place and MD5 in none.

The SHA-1 use is in `apps/api/src/lib/owner-id.ts`, lines 10–13. `uuidv5` calls `createHash("sha1")` to build an RFC 4122 version 5 UUID. `normalizeOwnerId` uses it to turn owner IDs that aren't valid UUIDs into stable UUIDs.

I rate this safe. The hash only produces a deterministic identifier. It isn't used for signing, integrity, authentication or secrecy, so a SHA-1 collision wouldn't break a security guarantee.

The inventory found no MD5 findings, and a text search of the JS and TS source found no MD5 or SHA-1 calls. The only other match was a base64 string in a test file.

```json
{"claims": [{"component": "", "file": "apps/api/src/lib/owner-id.ts", "lines": [10, 13], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"}]}
```