The repository has one use of MD5 or SHA-1, and it is a safe, non-cryptographic use. The inventory found no MD5 and one SHA-1 call. A text search of the repository for "md5" and "sha1" found nothing else in JavaScript or TypeScript source.

The call is in `apps/api/src/lib/owner-id.ts`, lines 10–13. It computes a SHA-1 digest to build a version-5 UUID (RFC 4122) in `uuidv5`. `normalizeOwnerId` uses that UUID as a stable ID when an owner ID isn't already a valid UUID.

I marked it safe because nothing relies on the hash for security. The hash is only a deterministic way to map a name to an identifier. It is not used for a signature, a MAC, integrity, authentication or secrecy, so SHA-1's collision weakness doesn't matter here.

```json
{"claims": [{"component": "", "file": "apps/api/src/lib/owner-id.ts", "lines": [10, 13], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"}]}
```