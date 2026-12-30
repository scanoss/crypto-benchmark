Those are only string literals, not calls.

I found no use of MD5 or SHA-1 in this repository's Go source. A case-insensitive search of the `.go` files for `md5`, `sha1` and `sha-1` returned two hits, and neither is a hash call:

- `shared/platform/redact/residual_test.go:163` has an MD5 digest as a test string, a sample for the redaction tests.
- `proxy/internal/middleware/hardening_test.go:691` has `md5(...)` inside a SQL string, run by the database and not by Go code.

I also searched for the `crypto/md5` and `crypto/sha1` imports and for `md5.` and `sha1.` calls, and found none. There is nothing to rate safe or unsafe.

```json
{"claims": []}
```