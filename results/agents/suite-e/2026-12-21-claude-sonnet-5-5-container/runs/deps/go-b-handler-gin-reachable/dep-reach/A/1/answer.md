Only one cryptographic use in the dependencies is visible to me, and it is reachable from the entry point.

The call path is:
- `main` registers the `/fingerprint` handler.
- The handler calls `liba.Fingerprint`.
- `liba.Fingerprint` calls `libb.Digest`.
- `libb.Digest` calls `sha256.Sum256`, a SHA-256 hash, at `libb/libb.go` line 6.

`liba` and `libb` are local modules that `go.mod` points to with `replace` directives. `liba/liba.go` has no cryptographic call of its own.

I couldn't inspect the third-party modules. These include gin, quic-go, `golang.org/x/crypto`, mongo-driver and the others listed in `go.mod`. There is no Go toolchain, module cache or `vendor` directory on this machine, and I was not allowed to download anything. Any cryptography inside them is therefore missing from this list, whether reachable or not. That likely includes `golang.org/x/crypto` and quic-go, which usually contain such calls. I did not report anything I couldn't see.

```json
{"claims": [{"component": "example.com/cbench/handler-gin/libb", "file": "libb.go", "lines": [6, 6], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"}]}
```