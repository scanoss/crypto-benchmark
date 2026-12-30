The application's entry point is `main()` in `app/main.go`. It calls `liba.Sign`, which calls `libb.Sign`. That function computes an HMAC with SHA-256, so I marked it reachable.

I found three cryptographic uses in the dependencies:
- **`libb/codec.go`, line 12:** `hmac.New(sha256.New, key)` builds an HMAC-SHA256. It is reachable. I report the HMAC as a MAC and the SHA-256 it uses as a hash, both on that line.
- **`libb/codec.go`, line 26:** `sha1.Sum(data)` is in `LegacyDigest`. Nothing calls that function, so it is unreachable.

`libb.Checksum` is only an XOR loop. It isn't cryptographic, so I left it out.

I only read the files. I didn't build the project or run a call-graph tool.

```json
{"claims": [
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [12, 12], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [12, 12], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"},
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [26, 26], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```