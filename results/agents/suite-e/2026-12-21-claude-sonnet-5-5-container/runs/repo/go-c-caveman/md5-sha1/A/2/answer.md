I found no Go call that computes MD5 or SHA-1. The Go code has no `crypto/md5` or `crypto/sha1` import. It also has no `md5.New`, `md5.Sum`, `sha1.New` or `sha1.Sum` call. A case-insensitive search for "md5", "sha1", "sha-1" and "sha_1" in the `.go` files returned two hits. Neither is a use under your definition:

- `proxy/internal/middleware/hardening_test.go:691` has `md5(...)` inside a SQL string. It is text sent to a database and is not a Go hashing call.
- `shared/platform/redact/residual_test.go:163` has a sample 32-hex string labelled "md5 digest". It is test data for a redaction check, and nothing is hashed.

The hashing the repository does use is SHA-256 and HMAC-SHA-256, for example in `gateway/proxy.go` and `nativeruntime/marker.go`. I did not claim those, because you asked only about MD5 and SHA-1. I read only the first 30 lines of the second search, so I did not review every hit beyond the ones shown.

```json
{"claims": []}
```