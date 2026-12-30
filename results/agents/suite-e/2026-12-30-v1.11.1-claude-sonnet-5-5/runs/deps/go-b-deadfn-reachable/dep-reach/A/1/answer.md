The application's entry point is `main` in `app/main.go`. It calls `liba.Sign`, which calls `libb.Sign`. That function computes an HMAC with SHA-256 and a hard-coded key, so those uses are reachable.

`libb.LegacyDigest` computes SHA-1. Nothing in the application or in `liba` calls it, so that use is unreachable. `libb.Checksum` is reachable only through `liba.Checksum`, which `main` doesn't call. It is a plain XOR loop and not cryptography, so I didn't report it.

I read the source files only. I couldn't run a call-graph tool, because the shell was denied.

The HMAC call is on line 12 of `libb/codec.go`. It passes `sha256.New` as the hash, so the SHA-256 use is on the same line. I reported it as two claims, HMAC (mac) and SHA-256 (hash).

```json
{"claims": [
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [12, 12], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [12, 12], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"},
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [26, 26], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```