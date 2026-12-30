I found no MD5 or SHA-1 uses in this repository's Go code, so there are no claims to report.

I searched every `.go` file, test files included, for the `crypto/md5` and `crypto/sha1` imports, for `md5.` and `sha1.` calls, and for any mention of `md5` or `sha1`. The search found only two matches, and neither is a call to a hash function:

- **`shared/platform/redact/residual_test.go:163`:** a test fixture string holding an example MD5 digest (`5d41402a…`). It is data used to test redaction, and nothing computes a hash.
- **`proxy/internal/middleware/hardening_test.go:691`:** the SQL text `md5(v::text)` inside a query string. It would run in the database as test-data generation, not as a Go call to a crypto library.

```json
{"claims": []}
```