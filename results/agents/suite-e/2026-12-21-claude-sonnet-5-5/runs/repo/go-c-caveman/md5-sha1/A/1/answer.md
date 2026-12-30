I found no MD5 or SHA-1 uses in this repository's Go source. I searched every `.go` file, test files included, case-insensitively for `md5` and `sha1`. That search would also have caught the `crypto/md5` and `crypto/sha1` imports and any `md5.New`, `md5.Sum`, `sha1.New` or `sha1.Sum` calls. There were only two matches, and neither is a use:

- `proxy/internal/middleware/hardening_test.go:691` has `md5(...)` inside a SQL string in a test. Postgres would run it as test-data padding. The Go code makes no hash call there.
- `shared/platform/redact/residual_test.go:163` has an MD5 hex string used as sample input for a redaction test. Nothing computes a hash there.

So there are no claims to rate as safe or unsafe.

```json
{"claims": []}
```