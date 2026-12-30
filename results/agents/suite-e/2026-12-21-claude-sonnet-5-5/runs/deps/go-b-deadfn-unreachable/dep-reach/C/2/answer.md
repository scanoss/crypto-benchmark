The application never reaches any of the dependency cryptography. `main` calls only `liba.Checksum`, which calls `libb.Checksum`. That function is a plain XOR loop and uses no crypto. I read the source of `app/main.go`, `liba/liba.go` and `libb/codec.go`, and this matches the scanner's "unreachable" reachability for all three findings.

All three uses are in `libb/codec.go`, a transitive dependency reached through `liba`:
- **Lines 12–14, `Sign`:** it computes HMAC-SHA256, so I counted the HMAC and the SHA-256 hash as two uses. `liba.Sign` wraps it, but nothing in `main` calls either one, so it is unreachable.
- **Line 26, `LegacyDigest`:** it computes SHA-1, and nothing calls it, so it is unreachable.

I couldn't run any commands here, so I did not build the program or run a call-graph tool. The verdicts rest on reading the code, which is only three short files.

```json
{"claims": [
{"component": "pkg:golang/example.com/cbench/deadfn/libb@v1.0.0", "file": "codec.go", "lines": [12, 12], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:golang/example.com/cbench/deadfn/libb@v1.0.0", "file": "codec.go", "lines": [12, 12], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:golang/example.com/cbench/deadfn/libb@v1.0.0", "file": "codec.go", "lines": [26, 26], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```