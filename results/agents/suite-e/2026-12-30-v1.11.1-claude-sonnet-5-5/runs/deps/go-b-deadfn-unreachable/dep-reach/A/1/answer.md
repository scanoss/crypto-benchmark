The application's entry point is `main()` in `app/main.go`. It calls only `liba.Checksum`, which calls `libb.Checksum`. That function is a plain XOR loop and uses no cryptography. None of the cryptography in the two dependencies is reachable from `main`.

`libb/codec.go` contains three cryptographic uses, all unreachable:
- **HMAC-SHA256 (lines 12–14):** `libb.Sign` builds the MAC with `hmac.New(sha256.New, key)`. `liba.Sign` calls it, but nothing calls `liba.Sign`. The HMAC and the SHA-256 inside it are one use, so I reported them as one claim.
- **SHA-1 (line 26):** `libb.LegacyDigest` calls `sha1.Sum`. Nothing calls it at all.

I read the source of both dependencies and the app's `main.go`, and traced the calls by hand. I didn't build the project or run a call-graph tool.

```json
{"claims": [
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [12, 14], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [26, 26], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```