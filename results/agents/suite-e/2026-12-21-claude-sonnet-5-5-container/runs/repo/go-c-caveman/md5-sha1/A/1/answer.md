I found no MD5 or SHA-1 uses in this repository's Go code. I searched every `.go` file, excluding vendored directories, for `crypto/md5`, `crypto/sha1`, `md5.` and `sha1.`. I also did a case-insensitive search for "md5", "sha1" and "sha-1". The search returned two hits, and neither is a call:

- `shared/platform/redact/residual_test.go:163` has a sample MD5 hex string in a test table. It is data for a redaction test, not a hash operation.
- `proxy/internal/middleware/hardening_test.go:691` has the SQL function `md5(...)` inside a query string. The database would run it, not the Go code, so I didn't count it as a call.

With no calls, there are no claims to rate safe or unsafe.

```json
{"claims": []}
```