The repository has one use of MD5 or SHA-1, and it is a safe, non-cryptographic use. It is a SHA-1 hash in `apps/api/src/lib/owner-id.ts` (line 10). I found no MD5 use.

The inventory shows no MD5 findings and one SHA-1 finding. A text search of the JavaScript and TypeScript files for `md5` and `sha1` found nothing else. The only other hit was part of a base64 string in a test file, not a hash call.

The SHA-1 call builds a version-5 UUID (RFC 4122) for `normalizeOwnerId`. It turns owner IDs that aren't valid UUIDs into stable identifiers, so the hash only produces a deterministic ID. Nothing in the code uses it for a signature, authentication, integrity check or secret. A SHA-1 collision would at most make two owner IDs map to the same normalized ID, and the code doesn't treat that ID as a security boundary. I rated it safe.

```json
{"claims": [{"component": "", "file": "apps/api/src/lib/owner-id.ts", "lines": [10, 13], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"}]}
```