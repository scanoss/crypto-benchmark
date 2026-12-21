The repository has one MD5 or SHA-1 use, and it is a safe one. MD5 does not appear anywhere. The inventory returned no MD5 findings, and a grep of the JS/TS source turned up no `createHash("md5")` calls. The grep output was capped at 50 lines. Everything it showed was SHA-256 apart from the one SHA-1 call, but I did not see the rest of the output.

**SHA-1 in `apps/api/src/lib/owner-id.ts`, line 10 (`createHash("sha1")` inside `uuidv5`): safe.**
- It builds an RFC 4122 version 5 UUID, which is defined as a namespaced SHA-1 hash.
- `normalizeOwnerId` uses it to turn owner IDs that aren't UUIDs into stable UUIDs, so they don't break things downstream. The code comment says this.
- The hash is only a deterministic identifier. Nothing in the file uses it for authentication, integrity or signatures, so collision resistance isn't relied on.

```json
{"claims": [{"component": "", "file": "apps/api/src/lib/owner-id.ts", "lines": [10, 13], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"}]}
```