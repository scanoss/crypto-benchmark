I found no use of MD5 or SHA-1 in this repository's Go code.

- The crypto inventory has no MD5 or SHA-1 findings.
- A case-insensitive search of the `.go` files for "md5" and "sha1" returned two hits, and neither is a call to a hash function:
  - `proxy/internal/middleware/hardening_test.go:691` is a SQL string with Postgres `md5(...)`. It only builds filler test data in the database, and nothing relies on it for security. Go never calls an MD5 function there.
  - `shared/platform/redact/residual_test.go:163` is a literal 32-hex string in a table of sample inputs, probably for redaction tests. It is a constant, not a hash computation.

So there is nothing to report as safe or unsafe.

```json
{"claims": []}
```