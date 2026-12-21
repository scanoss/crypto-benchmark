MD5 appears in one place, and it is a safe use. I found no SHA-1 use. I searched every `.go` file case-insensitively for `md5` and `sha1`, and that returned only two matches:

- **`proxy/internal/middleware/hardening_test.go:691` (MD5, safe).** A test builds a SQL query string that calls Postgres `md5(v::text)` through `repeat(...)`. It only generates filler bytes for a payload of a chosen size, and nothing relies on the hash for security. This is not a Go-level hash call, but the SQL does compute an MD5. I counted it because the query is in the project's own source.
- **`shared/platform/redact/residual_test.go:163` (not a use).** The line is a literal MD5-looking hex string, `5d41402a…`, used as test input for the redaction check. No hash is computed there, so I did not report it.

```json
{"claims": [{"component": "", "file": "proxy/internal/middleware/hardening_test.go", "lines": [691, 691], "algorithm": "MD5", "what": "hash", "verdict": "safe"}]}
```