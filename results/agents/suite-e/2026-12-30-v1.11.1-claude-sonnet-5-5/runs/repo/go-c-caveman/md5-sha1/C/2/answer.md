I found no MD5 or SHA-1 use in this repository's Go code.

- The crypto inventory has no MD5 or SHA-1 findings.
- A case-insensitive grep of all `.go` files for `md5` and `sha1` found only two matches, and neither is a call to a hash function:
  - `proxy/internal/middleware/hardening_test.go:691` has `md5(...)` inside a SQL string. It builds filler test data in a Postgres query, so Go never calls a hash function. Nothing relies on it for security.
  - `shared/platform/redact/residual_test.go:163` has a sample MD5 hex string. It is test input for a redaction check, not a hash operation.

There are no Go imports of `crypto/md5` or `crypto/sha1` either. So nothing needs migrating for these two algorithms, and there are no claims to report.

```json
{"claims": []}
```