MD5 appears in one place in the Go source, and SHA-1 appears nowhere. The inventory scanner found no MD5 or SHA-1 findings, so I searched the `.go` files directly.

- **`proxy/internal/middleware/hardening_test.go`, line 691:** a test builds a SQL string that calls Postgres `md5(v::text)` to generate bulky filler rows. Nothing relies on the hash for security, so I marked it safe. It is SQL inside a Go string rather than a Go crypto call, so it is a borderline use.
- **`shared/platform/redact/residual_test.go`, line 163:** this is only a sample MD5-looking hex string used as redaction test data. It is not a hash operation, so I did not report it.

There are no unsafe uses.

```json
{"claims": [{"component": "", "file": "proxy/internal/middleware/hardening_test.go", "lines": [691, 691], "algorithm": "MD5", "what": "hash", "verdict": "safe"}]}
```