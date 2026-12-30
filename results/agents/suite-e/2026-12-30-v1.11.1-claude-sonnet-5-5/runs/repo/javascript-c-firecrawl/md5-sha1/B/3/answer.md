The repository has one use of MD5 or SHA-1, and it is a safe, non-cryptographic use. I found no MD5 uses.

The SHA-1 use is in `apps/api/src/lib/owner-id.ts`, line 10. It calls `createHash("sha1")` from `node:crypto`. The call chain is `normalizeOwnerId`, then `uuidv5`, then `digest`. UUIDv5 is defined to use SHA-1 to turn a namespace and a name into a deterministic identifier. The hash is only used to derive an ID, so nothing relies on its collision resistance for security. I judged this from the function names and the call chain. I did not open the file's source, because my tools only show the inventory entry.

```json
{"claims": [{"component": "", "file": "apps/api/src/lib/owner-id.ts", "lines": [10, 10], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"}]}
```