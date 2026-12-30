None of the dependency cryptography is reachable from the application's entry point. `main` in `app/main.go` calls only `liba.Checksum`. That function calls `libb.Checksum`, which is a plain XOR loop and uses no crypto.

All three cryptographic uses are in `libb/codec.go`, a transitive dependency reached through `liba`. The inventory scanner marks all three unreachable, and my read of the source agrees.

- **HMAC-SHA256 (line 12):** `hmac.New(sha256.New, key)` is inside `libb.Sign`. `liba.Sign` wraps it, but nothing calls `liba.Sign`. The HMAC and the SHA-256 it uses are on the same line, so they are two claims.
- **SHA-1 (line 26):** `sha1.Sum` is inside `libb.LegacyDigest`. Nothing in the code I searched calls it. My grep for `liba.` found only the `Checksum` call, and `LegacyDigest` is not a call target there.

I could not run a build or a call-graph tool here, because the shell was denied. The verdicts rest on the scanner output and on reading the sources with search and file reads.

```json
{"claims": [
{"component": "pkg:golang/example.com/cbench/deadfn/libb@v1.0.0", "file": "codec.go", "lines": [12, 12], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:golang/example.com/cbench/deadfn/libb@v1.0.0", "file": "codec.go", "lines": [12, 12], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:golang/example.com/cbench/deadfn/libb@v1.0.0", "file": "codec.go", "lines": [26, 26], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```