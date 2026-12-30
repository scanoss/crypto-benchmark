I found no MD5 or SHA-1 uses in this repository's Go code.

- The crypto inventory has no MD5 or SHA-1 findings.
- A case-insensitive search of every `.go` file for `md5` and `sha1` found only two matches, and neither is a use:
  - `proxy/internal/middleware/hardening_test.go:691` has `md5(...)` inside a SQL string. It builds filler test data in the database and isn't a Go hashing call. Nothing relies on it for security, so it would be safe anyway.
  - `shared/platform/redact/residual_test.go:163` has an MD5 hex digest as a string fixture for a redaction test. It's a constant, not a call that hashes anything.
- No `crypto/md5` or `crypto/sha1` imports or calls appear anywhere.

```json
{"claims": []}
```