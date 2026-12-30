The inventory shows one use of MD5 or SHA-1 in this repository. It is a SHA-1 hash in `apps/api/src/lib/owner-id.ts`, line 10, which calls `createHash("sha1")` from `node:crypto`. I found no MD5 use.

The call chain is `normalizeOwnerId`, then `uuidv5`, then `digest`. UUIDv5 is defined as a SHA-1 hash of a namespace and a name, so the hash here only derives a deterministic identifier. Nothing in the chain suggests it is used for a signature, an integrity check, authentication or a secret. I judge it safe.

I didn't open the source file. The inventory only returned the call chain and the matched line, so the verdict rests on the UUIDv5 pattern and not on a check of how callers use the resulting ID. If anything treats that ID as a security token, the verdict would change.

```json
{"claims": [{"component": "", "file": "apps/api/src/lib/owner-id.ts", "lines": [10, 10], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"}]}
```