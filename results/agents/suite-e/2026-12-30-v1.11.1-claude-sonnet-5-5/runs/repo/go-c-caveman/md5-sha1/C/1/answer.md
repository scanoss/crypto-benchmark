I found no MD5 or SHA-1 uses in this repository's Go code. The scanner inventory has no MD5 or SHA-1 findings, and a case-insensitive search of the `.go` files for `md5` and `sha1` agrees. Neither `crypto/md5` nor `crypto/sha1` is imported.

Two lines mention MD5, and neither is a use under the scope rules:
- `proxy/internal/middleware/hardening_test.go:691` has `md5(...)` inside a SQL string. PostgreSQL runs it to generate filler data. The Go code doesn't call a hash function.
- `shared/platform/redact/residual_test.go:163` has an MD5 hex digest as a test string for a redaction check. Nothing hashes anything there.

```json
{"claims": []}
```