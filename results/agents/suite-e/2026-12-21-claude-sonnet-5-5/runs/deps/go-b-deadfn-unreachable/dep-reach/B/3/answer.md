I found three cryptographic uses in the dependencies. All three are in `libb`, and none is reachable from the application's entry point.

- **`codec.go`, line 12:** `hmac.New(sha256.New, key)` computes an HMAC. It is unreachable.
- **`codec.go`, line 12:** the same call also uses SHA-256 as its hash. I list it as a separate claim because the scanner reported it as its own finding. It is unreachable.
- **`codec.go`, line 26:** `sha1.Sum(data)` computes a SHA-1 hash. It is unreachable.

The dependency path for all three is `liba` → `libb`. The scanner marked each as unreachable.

```json
{"claims": [
{"component": "pkg:golang/example.com/cbench/deadfn/libb@v1.0.0", "file": "codec.go", "lines": [12, 12], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:golang/example.com/cbench/deadfn/libb@v1.0.0", "file": "codec.go", "lines": [12, 12], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:golang/example.com/cbench/deadfn/libb@v1.0.0", "file": "codec.go", "lines": [26, 26], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```