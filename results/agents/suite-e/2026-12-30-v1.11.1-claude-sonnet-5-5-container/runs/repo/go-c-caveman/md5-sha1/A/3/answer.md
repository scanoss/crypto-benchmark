I found no MD5 or SHA-1 use in this repository's Go code, so I'm reporting no claims.

I searched all `.go` files outside vendored directories for imports of `crypto/md5` and `crypto/sha1`, for calls such as `md5.` and `sha1.`, and for the names MD5 and SHA1 in any case. Only two matches came back, and neither is a use:
- `shared/platform/redact/residual_test.go:163` has an MD5 digest as a test string. It is sample data for a redaction check, not a call.
- `proxy/internal/middleware/hardening_test.go:691` has `md5(...)` inside a SQL string. The database runs it, not Go code.

The crypto imports I checked use SHA-256, HMAC, TLS, x509 and ECDSA. That check printed only the first 30 matches, so I did not read the whole list. The MD5/SHA-1 searches were separate and complete.

```json
{"claims": []}
```