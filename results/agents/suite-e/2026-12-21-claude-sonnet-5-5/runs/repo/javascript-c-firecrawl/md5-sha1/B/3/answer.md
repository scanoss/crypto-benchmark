The inventory shows one use of MD5 or SHA-1 in the project, and it is safe. There are no MD5 findings at all.

The use is SHA-1 in `apps/api/src/lib/owner-id.ts` at line 10, a call to `createHash("sha1")` from `node:crypto`. It sits inside `uuidv5`, reached through `normalizeOwnerId`. UUIDv5 is defined to use SHA-1 to derive a deterministic identifier from a name. The hash maps an owner ID to a UUID and is not used for signing, integrity or authentication, so I rate it safe. I did not open the source file, only the inventory record and its call chain, so this verdict rests on the function names and the UUIDv5 role they imply.

```json
{"claims": [{"component": "", "file": "apps/api/src/lib/owner-id.ts", "lines": [10, 10], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"}]}
```