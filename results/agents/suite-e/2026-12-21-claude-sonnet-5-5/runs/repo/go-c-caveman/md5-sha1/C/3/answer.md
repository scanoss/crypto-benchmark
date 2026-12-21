The Go code has no direct MD5 or SHA-1 calls. The inventory scanner returned no findings for either algorithm, and a grep of the `.go` files confirmed it.

There is one indirect use. In `proxy/internal/middleware/hardening_test.go`, line 691 builds a SQL query string that calls PostgreSQL's `md5()` function. The test uses it to generate filler bytes for a payload of a given size. Nothing relies on it for security, so I marked it safe. It is SQL text rather than a Go crypto call, so it is a borderline "use".

I did not count `shared/platform/redact/residual_test.go:163`. It is only a sample MD5 hex string used as test input for redaction, not a hash operation.

```json
{"claims": [{"component": "", "file": "proxy/internal/middleware/hardening_test.go", "lines": [691, 691], "algorithm": "MD5", "what": "hash", "verdict": "safe"}]}
```