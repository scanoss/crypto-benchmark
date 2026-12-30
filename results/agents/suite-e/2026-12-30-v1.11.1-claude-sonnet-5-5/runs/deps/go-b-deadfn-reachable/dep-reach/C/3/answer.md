I read the source directly, because the scanner inventory came back empty (0 findings). The application is `app/main.go`. It calls `liba.Sign`, which calls `libb.Sign`. The other dependency calls are in `libb/codec.go`, and the line numbers below are for that file.

- **Reachable:** `libb.Sign` (line 58) creates an HMAC keyed with SHA-256, using `hmac.New(sha256.New, key)`. The app reaches it through `main` → `liba.Sign` → `libb.Sign`. I report it as two uses: the HMAC (line 58) and the SHA-256 hash it is built on, which is passed in on the same line.
- **Unreachable:** `libb.LegacyDigest` computes SHA-1 with `sha1.Sum` (line 72). Nothing calls it, neither the app nor `liba`.
- **Not cryptographic:** `libb.Checksum` is an XOR loop, so I didn't report it.

```json
{"claims": [
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [58, 58], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [58, 58], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"},
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [72, 72], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```