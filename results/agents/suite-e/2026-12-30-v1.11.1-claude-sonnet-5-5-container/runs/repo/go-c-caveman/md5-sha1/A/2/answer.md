I found no uses of MD5 or SHA-1 in this repository's Go code. I searched every `.go` file, test files included, for the `crypto/md5` and `crypto/sha1` imports and for `md5.` and `sha1.` calls. I also ran a broader case-insensitive search for "md5" or "sha1". There were no imports and no calls.

That broader search matched two lines, and neither is a use:
- `shared/platform/redact/residual_test.go:163` has an MD5 digest string as sample test data for the redactor. It is a string literal, not a call.
- `proxy/internal/middleware/hardening_test.go:691` has `md5(...)` inside a SQL string. It is database text, not a Go crypto call.

Since there are no uses, there are no "safe" or "unsafe" verdicts to give.

```json
{"claims": []}
```