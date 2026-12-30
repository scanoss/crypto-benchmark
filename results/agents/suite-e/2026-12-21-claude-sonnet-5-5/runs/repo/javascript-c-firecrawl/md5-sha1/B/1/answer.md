The inventory shows one use of MD5 or SHA-1 in the project, and it is a safe one. I didn't open the source file. I judged it from the inventory record, which gives the call, its call chain and the function names.

- **SHA-1:** `apps/api/src/lib/owner-id.ts`, line 10, calls `createHash("sha1")` from `node:crypto`. It sits inside `uuidv5`, which `normalizeOwnerId` calls. UUIDv5 is defined as a SHA-1 hash of a namespace and a name. Here it only derives a deterministic identifier from an owner ID. Nothing in the call chain signs, authenticates or checks integrity with the digest, so a SHA-1 collision would not break any security property. I rate it safe.
- **MD5:** the inventory has no MD5 findings.

```json
{"claims": [{"component": "", "file": "apps/api/src/lib/owner-id.ts", "lines": [10, 10], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"}]}
```