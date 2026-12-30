I found one MD5 use in the Go source and no SHA-1 use. I searched every `.go` file for "md5" and "sha1", ignoring case.

- **`proxy/internal/middleware/hardening_test.go`, line 691:** a test builds a SQL query that calls PostgreSQL's `md5(v::text)`. It uses the digest to generate filler bytes of a chosen size. Nothing relies on it for security, so I marked it safe. The call runs in the database, not in Go code, so it is a borderline "use" under your definition. I included it because I saw it.
- **`shared/platform/redact/residual_test.go`, line 163:** a string constant holding an example MD5 hex digest, used as test input for a redaction check. It isn't a call, so I didn't report it.

I found no imports of `crypto/md5` or `crypto/sha1`, and no other hashing calls that use either algorithm.

```json
{"claims": [{"component": "", "file": "proxy/internal/middleware/hardening_test.go", "lines": [691, 691], "algorithm": "MD5", "what": "hash", "verdict": "safe"}]}
```