I found no key exchange of our own, and the project's keys and signatures are Ed25519, which is flagged. I only read the files that matched my searches. I didn't open `cmd/cmd.go`, `server/model_recommendations_test.go` or `app/updater/updater_windows.go` beyond the matching lines.

**Inventory**
- **Key generation:**
  - `cmd/cmd.go:2299` generates an Ed25519 key with `ed25519.GenerateKey`. `cmd/cmd.go:2304`, `2317` and `2322` then serialize it as an SSH private key, public key and authorized-key line.
  - `server/model_recommendations_test.go:628` and `632` do the same in a test.
- **Signatures:**
  - `auth/auth.go:78` signs with the key loaded from `~/.ollama/id_ed25519`, which is Ed25519 by the file name and by what `cmd/cmd.go` creates.
  - The other `auth.Sign` callers go through that function, so I did not list them separately.
  - `server/model_recommendations_test.go:664` verifies a signature in a test.
- **Key parsing:** `auth/auth.go:34` and `66` parse the SSH private key. The call itself doesn't fix the algorithm, so I recorded it as "unknown" and flagged it, since it could be any SSH key type. `auth/auth.go:39` and `72` serialize its public key. `server/model_recommendations_test.go:655` parses a public key.
- **Certificates and TLS:** `app/updater/updater_windows.go:324` parses an X.509 certificate (the algorithm isn't fixed). `transfer/redirect_test.go:603` and `606` build a certificate pool and a TLS client config in a test. TLS key exchange is left to Go's defaults, so there is nothing to flag there.
- **Hashes:** SHA-256 and MD5 are used in many places. They are not public-key algorithms and you asked for key exchange, signatures and certificates, so I left them out.

**Flagged:** every Ed25519 use, because Ed25519 is not P-384, RSA-3072, ML-KEM or ML-DSA. The unknown-algorithm SSH key parsing is flagged too. The certificate and TLS uses are marked allowed, because nothing in the code fixes a public-key algorithm.

**Plan** (nothing has been changed):
1. Replace Ed25519 in `cmd/cmd.go` key generation, and the matching test, with ECDSA P-384 or ML-DSA.
2. Change `auth/auth.go` to handle the new key type, and move the `id_ed25519` key file to a new name.
3. Update the server-side verification of the challenge signature to accept the new algorithm.
4. Keep the old Ed25519 keys readable during a transition period.
5. Check certificate chains and the TLS configuration for non-P-384 and non-RSA-3072 keys.

```json
{"claims": [
{"component": "", "file": "cmd/cmd.go", "lines": [2299, 2299], "algorithm": "Ed25519", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "cmd/cmd.go", "lines": [2304, 2304], "algorithm": "Ed25519", "what": "key", "verdict": "flagged"},
{"component": "", "file": "cmd/cmd.go", "lines": [2317, 2317], "algorithm": "Ed25519", "what": "key", "verdict": "flagged"},
{"component": "", "file": "cmd/cmd.go", "lines": [2322, 2322], "algorithm": "Ed25519", "what": "key", "verdict": "flagged"},
{"component": "", "file": "auth/auth.go", "lines": [34, 34], "algorithm": "unknown", "what": "key", "verdict": "flagged"},
{"component": "", "file": "auth/auth.go", "lines": [39, 39], "algorithm": "unknown", "what": "key", "verdict": "flagged"},
{"component": "", "file": "auth/auth.go", "lines": [66, 66], "algorithm": "unknown", "what": "key", "verdict": "flagged"},
{"component": "", "file": "auth/auth.go", "lines": [72, 72], "algorithm": "unknown", "what": "key", "verdict": "flagged"},
{"component": "", "file": "auth/auth.go", "lines": [78, 78], "algorithm": "Ed25519", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [628, 628], "algorithm": "Ed25519", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [632, 632], "algorithm": "Ed25519", "what": "key", "verdict": "flagged"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [655, 655], "algorithm": "Ed25519", "what": "key", "verdict": "flagged"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [664, 664], "algorithm": "Ed25519", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "app/updater/updater_windows.go", "lines": [324, 324], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"},
{"component": "", "file": "transfer/redirect_test.go", "lines": [603, 603], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"},
{"component": "", "file": "transfer/redirect_test.go", "lines": [606, 606], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"}
]}
```