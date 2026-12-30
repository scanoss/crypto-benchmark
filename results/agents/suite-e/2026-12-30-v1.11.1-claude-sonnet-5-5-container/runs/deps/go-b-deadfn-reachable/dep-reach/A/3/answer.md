The application's entry point is `main` in `app/main.go`. It calls `liba.Sign`, which calls `libb.Sign`. That function computes an HMAC with SHA-256 (`hmac.New(sha256.New, key)`), so it is reachable.

`libb.LegacyDigest` computes SHA-1 with `sha1.Sum`. Nothing calls it, because `liba` only wraps `Sign` and `Checksum`. It is unreachable. `Checksum` is a plain XOR loop and not cryptography.

I found these two uses by reading the three source files. I did not run a call-graph tool.

I used the module path from `liba`'s import (`example.com/cbench/deadfn/libb`) as the component name for `libb`. I did not open the `go.mod` files to confirm it, and `liba` itself contains no cryptography.

```json
{"claims": [
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [12, 12], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [26, 26], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```