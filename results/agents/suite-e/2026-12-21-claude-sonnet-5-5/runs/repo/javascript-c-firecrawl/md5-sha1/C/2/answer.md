The repository has one MD5/SHA-1 use. It's SHA-1 in `apps/api/src/lib/owner-id.ts`, line 10, and it is safe. I found no MD5 use. The scanner inventory returned nothing for MD5, and a grep of the JS/TS sources turned up only a base64 string in a test file.

The SHA-1 call is `createHash("sha1")`, inside `uuidv5`. It builds a deterministic RFC 4122 version-5 UUID from a non-UUID owner ID, so the output is just an identifier. Nothing uses it for authentication, signing or integrity, so collision resistance doesn't matter here.

```json
{"claims": [{"component": "", "file": "apps/api/src/lib/owner-id.ts", "lines": [10, 13], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"}]}
```