I found no MD5 or SHA-1 uses in this repository's Go code.

- **Inventory:** the scanner returned no MD5 or SHA-1 findings.
- **Grep:** a case-insensitive search of the `.go` files for `md5` and `sha1` matched two lines, and neither is a call to a hash function.
  - `proxy/internal/middleware/hardening_test.go:691` has `md5(...)` inside a SQL string. PostgreSQL would run it, and it only generates filler test data. The Go code never calls `crypto/md5`.
  - `shared/platform/redact/residual_test.go:163` has an MD5 digest as a literal test string. It is sample data for a redaction test, not a hash computation.

Neither line counts as a use under your definition, so I made no claims.

```json
{"claims": []}
```