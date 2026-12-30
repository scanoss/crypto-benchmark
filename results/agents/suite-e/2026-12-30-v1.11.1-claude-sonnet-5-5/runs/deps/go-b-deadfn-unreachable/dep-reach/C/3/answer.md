I read the source directly, because the scanner inventory came back empty. The application's entry point is `main` in `app/main.go`. It calls only `liba.Checksum`, which calls `libb.Checksum`. That function is a plain XOR loop and does no cryptography.

The cryptographic uses are all in the dependency `libb`, in `codec.go`. None of them is reachable from `main`:

- **Lines 12–14, HMAC-SHA256 (unreachable):** `libb.Sign` builds the HMAC with `hmac.New(sha256.New, key)`, then writes the data and sums it. `liba.Sign` wraps it, but `main` never calls either.
- **Line 12, SHA-256 (unreachable):** `sha256.New` is passed to `hmac.New` on the same line, so it is the hash inside that HMAC. I reported it as its own claim.
- **Line 28, SHA-1 (unreachable):** `libb.LegacyDigest` calls `sha1.Sum`, and nothing calls `LegacyDigest`.

I found no cryptography that `main` reaches.

```json
{"claims": [
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [12, 14], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [12, 12], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"},
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [28, 28], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```