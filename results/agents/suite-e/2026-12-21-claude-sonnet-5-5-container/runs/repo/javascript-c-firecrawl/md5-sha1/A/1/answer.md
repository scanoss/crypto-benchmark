I found one use of MD5 or SHA-1 in the repository's JavaScript and TypeScript source. It is in `apps/api/src/lib/owner-id.ts`, lines 10–13, where `createHash("sha1")` builds a version-5 UUID, which is a name-based UUID defined to use SHA-1.

I rate it **safe**. The function only maps a non-UUID owner ID to a stable identifier, and the code comment says it matches the `uuid` package's `v5()`. Nothing there depends on the hash for security. It is not used for authentication, signatures or integrity checks, and collision resistance isn't needed.

I searched case-insensitively for `md5`, `sha1` and `sha-1` in the in-scope files. The only other hit was a base64 string in a test file (`scrape-image-ocr.test.ts`), which is not a use. I also listed the `createHash`, `createHmac` and `.digest` calls, and every other one uses SHA-256. The listing was capped at 60 lines, so it may not have shown every call. It could only hide a call that a name search for `md5` or `sha1` would have found anyway, and that search came up empty.

```json
{"claims": [{"component": "", "file": "apps/api/src/lib/owner-id.ts", "lines": [10, 13], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"}]}
```