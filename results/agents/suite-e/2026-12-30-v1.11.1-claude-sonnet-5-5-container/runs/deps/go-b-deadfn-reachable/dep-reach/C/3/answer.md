The scanner inventory came back empty, so I read the source directly. The app calls `liba.Sign`, which calls `libb.Sign`. That function uses HMAC-SHA256, so I marked it reachable. `libb.LegacyDigest` uses SHA-1, and nothing in the app calls it, so I marked it unreachable. `Checksum` is an XOR loop with no cryptography, so I left it out.

`sha256.New` is passed to `hmac.New` as the hash for the HMAC. I reported that as one HMAC use on the `hmac.New` line rather than as a separate hash use.

```json
{"claims": [
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [34, 36], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [48, 48], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```