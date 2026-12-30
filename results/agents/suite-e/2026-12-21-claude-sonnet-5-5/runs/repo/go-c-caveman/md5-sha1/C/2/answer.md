I found no Go call that uses MD5 or SHA-1. The inventory has no MD5 or SHA-1 findings, and a case-insensitive search of the `.go` files for `md5` and `sha1` matched only two lines:

- `proxy/internal/middleware/hardening_test.go:691` is a SQL string in a test. It calls Postgres's `md5()` to build filler data for the test rows. Go does no hashing here, and nothing depends on the hash for security. I did not count it as a use.
- `shared/platform/redact/residual_test.go:163` is a string literal that holds a sample MD5 digest. It is test data for a redaction check, not a hash call, so I did not count it either.

Since I found no uses, there is nothing to mark "safe" or "unsafe".

```json
{"claims": []}
```