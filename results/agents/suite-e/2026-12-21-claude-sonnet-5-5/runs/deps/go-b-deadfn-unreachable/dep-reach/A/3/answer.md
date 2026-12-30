Main calls only `liba.Checksum`, which calls `libb.Checksum`. That function is a plain XOR and uses no cryptography. So none of the cryptographic uses in the dependencies is reachable from `main`.

The dependency uses I found, all in `libb/codec.go`, are unreachable:
- **Lines 12–14, `libb.Sign`:** HMAC with SHA-256. `liba.Sign` wraps it, but nothing calls `liba.Sign`.
- **Line 12:** `sha256.New` is passed to `hmac.New` as part of the same call, so I counted it with the HMAC claim rather than as a separate hash use.
- **Line 26, `libb.LegacyDigest`:** SHA-1. Nothing calls it.

I read the code by hand and did not run a call-graph tool. The app is small enough that the call paths are easy to follow.

```json
{"claims": [
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [12, 14], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [26, 26], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```