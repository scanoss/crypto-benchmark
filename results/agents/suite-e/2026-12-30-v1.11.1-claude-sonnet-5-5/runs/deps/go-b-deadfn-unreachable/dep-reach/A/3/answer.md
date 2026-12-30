The application's entry point is `main` in `app/main.go`. It calls only `liba.Checksum`, which calls `libb.Checksum`. That function is a plain XOR loop and uses no cryptography.

The cryptographic uses are all in `libb/codec.go`, and none of them is reachable from `main`:
- **Lines 12–14, HMAC-SHA-256:** `libb.Sign` builds an HMAC with `hmac.New(sha256.New, key)`. `liba.Sign` calls it, but nothing calls `liba.Sign`, so this is unreachable. It is one use of HMAC, and I report the SHA-256 inside it as a second claim.
- **Line 26, SHA-1:** `libb.LegacyDigest` calls `sha1.Sum`. Nothing calls this function at all, so it is unreachable.

I couldn't run any commands, so I read the three dependency files and `main.go` directly. The call paths above come from reading the code, not from a call-graph tool.

```json
{"claims": [
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [12, 14], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [12, 12], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"},
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [26, 26], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```