I found no MD5 or SHA-1 use in this repository's Go code. I searched every `.go` file, test files included, for `md5` and `sha1`, case-insensitive. That would also catch `crypto/md5` and `crypto/sha1` imports and calls. Only two lines matched, and neither is a Go call that hashes anything:

- `proxy/internal/middleware/hardening_test.go:691` has `md5(...)` inside a SQL string. The test sends it to PostgreSQL to build filler data of a given size. Go doesn't compute the hash, and nothing relies on it for security. I left it out of the claims because it's SQL text, not a Go call. If you count it as a use, it would be safe.
- `shared/platform/redact/residual_test.go:163` has a literal MD5-looking hex string. It's sample input for a redaction test, so no hash is computed.

```json
{"claims": []}
```