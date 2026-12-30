I found no MD5 or SHA-1 use in this repository's Go code. The inventory scanner returned no findings for either algorithm. A case-insensitive search of all `.go` files for `md5` and `sha1` found only two matches, and neither is a call that performs a hash:

- `proxy/internal/middleware/hardening_test.go:691` has `md5(...)` inside a SQL string in a test. The database runs it to generate filler data, not Go code. Nothing relies on it for security.
- `shared/platform/redact/residual_test.go:163` has an MD5 hex digest as a string literal. It is test input for the redaction logic, not a hash computation.

So there are no safe or unsafe claims to report.

```json
{"claims": []}
```