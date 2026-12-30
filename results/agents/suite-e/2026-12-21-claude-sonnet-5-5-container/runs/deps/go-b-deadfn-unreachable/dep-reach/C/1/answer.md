All three cryptographic uses are in `libb` (`example.com/cbench/deadfn/libb@v1.0.0`, file `codec.go`), and none of them is reachable from the entry point.

The entry point is `app/main.go`. It calls only `liba.Checksum`, which calls `libb.Checksum`. That function is a plain XOR loop and does no cryptography.

- **`libb.Sign` (line 12):** this builds an HMAC with SHA-256 (`hmac.New(sha256.New, key)`). `liba.Sign` wraps it, but nothing in the application calls `liba.Sign`. The scanner reports two findings for this line, HMAC and SHA-256, so I list both.
- **`libb.LegacyDigest` (line 26):** this computes a SHA-1 hash (`sha1.Sum`). Nothing calls it.

I read `app/main.go`, `liba/liba.go` and `libb/codec.go` to confirm the scanner's "unreachable" verdicts.

```json
{"claims": [
{"component": "pkg:golang/example.com/cbench/deadfn/libb@v1.0.0", "file": "codec.go", "lines": [12, 12], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:golang/example.com/cbench/deadfn/libb@v1.0.0", "file": "codec.go", "lines": [12, 12], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:golang/example.com/cbench/deadfn/libb@v1.0.0", "file": "codec.go", "lines": [26, 26], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```