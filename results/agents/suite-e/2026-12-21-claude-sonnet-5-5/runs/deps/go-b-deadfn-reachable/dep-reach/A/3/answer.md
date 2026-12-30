Two dependencies, `liba` and `libb`, sit behind the application's entry point (`main` in `app/main.go`). Only `libb` makes cryptographic calls, in `codec.go`.

**Reachable.** `main` calls `liba.Sign`, which calls `libb.Sign`. That function does these two things:
- At line 12 it creates an HMAC keyed with SHA-256 (`hmac.New(sha256.New, key)`).
- At line 14 it computes the MAC with `mac.Sum`.

I report the HMAC-SHA-256 use once, at line 12, because that is the call that creates the MAC object.

**Unreachable.** `libb.LegacyDigest` computes SHA-1 at line 26 with `sha1.Sum(data)`. Nothing calls it, so no path from `main` reaches it.

`libb.Checksum` is an XOR loop, so it isn't cryptography. `liba` has no cryptographic calls of its own.

```json
{"claims": [
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [12, 12], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [26, 26], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```