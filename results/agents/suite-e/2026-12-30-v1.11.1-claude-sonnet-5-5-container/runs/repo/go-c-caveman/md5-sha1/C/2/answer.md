I found one place in the Go source that uses MD5, and it is a safe use. I found no SHA-1 use. The scanner inventory had no MD5 or SHA-1 findings, so I searched the `.go` files directly for both names.

- **MD5, safe:** `proxy/internal/middleware/hardening_test.go:691` is a test SQL query string. It calls Postgres `md5(v::text)` to generate repeatable filler bytes for a payload of a chosen size. Nothing relies on the hash for security. This is MD5 run by the database inside a query string, not a Go crypto call, so it is borderline as a "use". I included it because the question asks where the repository uses MD5.
- **Not a use:** `shared/platform/redact/residual_test.go:163` holds a sample MD5 hex string. It is test data for a redaction pattern, and no hash is computed there, so I left it out.

```json
{"claims": [{"component": "", "file": "proxy/internal/middleware/hardening_test.go", "lines": [691, 691], "algorithm": "MD5", "what": "hash", "verdict": "safe"}]}
```