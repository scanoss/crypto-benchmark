I found no MD5 or SHA-1 use in the Go source. I searched every `.go` file, test files included, for "md5" and "sha1" in any case. That search finds `crypto/md5` and `crypto/sha1` imports and calls, and there are none. Only two lines matched, and neither is a Go cryptographic call:

- `proxy/internal/middleware/hardening_test.go:691` has the SQL function `md5(...)` inside a query string. The test uses it to generate filler data in Postgres, so it is not a call from Go code. Nothing there relies on it for security.
- `shared/platform/redact/residual_test.go:163` has a hard-coded sample MD5 hex string. The redaction test uses it as input, so it is a constant and not a call.

I report no claims.

```json
{"claims": []}
```