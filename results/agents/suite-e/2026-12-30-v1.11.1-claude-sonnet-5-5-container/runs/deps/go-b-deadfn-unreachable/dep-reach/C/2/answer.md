The scanner inventory came back empty, so I read the dependency source directly. The app's entry point is `main()` in `app/main.go`. It calls only `liba.Checksum`, which calls `libb.Checksum`, and that function is a plain XOR loop with no cryptography.

There are two cryptographic uses in the dependencies, and `main()` reaches neither:

- **`libb/codec.go` lines 12–14:** `Sign` computes an HMAC-SHA256. Only `liba.Sign` calls it, and nothing reachable from `main()` calls `liba.Sign`. I report it as one HMAC use, with SHA-256 as the hash it is built on. It is unreachable.
- **`libb/codec.go` line 26:** `LegacyDigest` computes a SHA-1 hash. Nothing calls it at all. It is unreachable.

The application therefore reaches no dependency cryptography at runtime.

```json
{"claims": [
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [12, 14], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [26, 26], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```