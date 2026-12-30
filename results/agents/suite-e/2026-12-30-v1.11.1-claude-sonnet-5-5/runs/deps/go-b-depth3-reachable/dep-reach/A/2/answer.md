The application calls one cryptographic use inside its dependencies, and it is reachable. I found nothing unreachable.

The call chain is `app/main.go` `main`, then `run`, `liba.Seal`, `libb.Seal` and `libc.Mac`. `libc.Mac` is in `libc/libc.go`. It computes an HMAC-SHA256 with a hardcoded key.

- Line 11 calls `hmac.New(sha256.New, key)`, which creates the HMAC and selects SHA-256.
- Lines 12 and 13 feed in the data and return the tag.

I report it as a single use of HMAC, with SHA-256 as the underlying hash, at lines 11–13. `liba` and `libb` only pass the data along and do no cryptography. I read all four source files and the application's `go.mod`. I did not read the `go.mod` files of the three libraries, and I ran no tooling.

```json
{"claims": [{"component": "example.com/cbench/depth3/libc", "file": "libc/libc.go", "lines": [11, 13], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```