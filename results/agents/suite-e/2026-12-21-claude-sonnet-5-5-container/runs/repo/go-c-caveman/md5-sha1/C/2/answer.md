I found no use of MD5 or SHA-1 in this repository's Go code. The inventory scanner returned nothing for either algorithm. A case-insensitive search of every `.go` file for `md5` and `sha1` turned up two matches, and neither is a use:

- `proxy/internal/middleware/hardening_test.go:691` is the SQL function `md5(...)` inside a test query string. The database runs it to generate filler data, and Go code never calls an MD5 function. Nothing relies on it for security, so it would be "safe" if you count it.
- `shared/platform/redact/residual_test.go:163` is a literal 32-character hex string used as a test fixture for the redaction logic. It is only data and nothing computes a hash.

I did not check for `crypto/md5` or `crypto/sha1` imports separately. Any such call would have matched the search.

```json
{"claims": []}
```