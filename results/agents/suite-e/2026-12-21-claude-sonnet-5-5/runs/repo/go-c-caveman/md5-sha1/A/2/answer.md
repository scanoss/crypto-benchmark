I found no MD5 or SHA-1 uses in this repository's Go code. I searched every `.go` file, test files included, for "md5" and "sha1" in any letter case. Two lines matched, and neither is a call to a hash function:

- `proxy/internal/middleware/hardening_test.go:691` has `md5(...)` inside a SQL string. It builds filler test data in Postgres, so Go code never calls MD5 there. It isn't a use under the scope rules, and nothing relies on it for security anyway.
- `shared/platform/redact/residual_test.go:163` has an MD5 hex digest as a string literal. It's sample input for a redaction test, not a hash computation.

The search matched on the names "md5" and "sha1", so a hash reached only through some other name would not have shown up. I didn't search for one.

```json
{"claims": []}
```