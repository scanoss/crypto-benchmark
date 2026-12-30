No, the repository is not ready for post-quantum cryptography. Every quantum-vulnerable use I found is Ed25519, or an SSH key handled around it. I found no RSA, ECDSA, ECDH or DH calls. I did not verify the TLS usage in `transfer/redirect_test.go` beyond seeing the `tls.Config`.

The scanner reports no other public-key cryptography. The rest of its inventory is SHA-256, MD5 and random-number generation, which a quantum computer doesn't break in the same way.

**Production code (reachable):**
- `cmd/cmd.go:2299` generates an Ed25519 keypair, and `cmd/cmd.go:2304` serializes the private key in SSH format.
- `cmd/cmd.go:2322` serializes the public key in SSH authorized-key format.
- `auth/auth.go:34` and `auth/auth.go:66` parse the SSH private key.
- `auth/auth.go:39` and `auth/auth.go:72` serialize the public key in SSH authorized-key format.
- `auth/auth.go:78` signs data with the SSH private key. I found this by searching the source, not through the scanner. It is the signing step behind `auth.Sign`, which the code calls from several places (for example `api/client.go:89` and `server/auth.go:68`). The key type comes from the user's key file and the generator in `cmd.go` produces Ed25519, so I recorded this as Ed25519.

**Test code:**
- `server/model_recommendations_test.go:628` generates an Ed25519 key.
- `server/model_recommendations_test.go:632` serializes the private key.
- `server/model_recommendations_test.go:655` parses the public key.
- `server/model_recommendations_test.go:664` verifies an SSH signature.

**Unclear:**
- `app/updater/updater_windows.go:324` parses an X.509 certificate. The scanner marks it unreachable, and the call itself doesn't fix a key algorithm. I recorded it as unknown.

```json
{"claims": [
{"component": "", "file": "cmd/cmd.go", "lines": [2299, 2299], "algorithm": "Ed25519", "what": "key-generation", "verdict": "vulnerable"},
{"component": "", "file": "cmd/cmd.go", "lines": [2304, 2304], "algorithm": "Ed25519", "what": "key", "verdict": "vulnerable"},
{"component": "", "file": "cmd/cmd.go", "lines": [2322, 2322], "algorithm": "Ed25519", "what": "key", "verdict": "vulnerable"},
{"component": "", "file": "auth/auth.go", "lines": [34, 34], "algorithm": "Ed25519", "what": "key", "verdict": "vulnerable"},
{"component": "", "file": "auth/auth.go", "lines": [39, 39], "algorithm": "Ed25519", "what": "key", "verdict": "vulnerable"},
{"component": "", "file": "auth/auth.go", "lines": [66, 66], "algorithm": "Ed25519", "what": "key", "verdict": "vulnerable"},
{"component": "", "file": "auth/auth.go", "lines": [72, 72], "algorithm": "Ed25519", "what": "key", "verdict": "vulnerable"},
{"component": "", "file": "auth/auth.go", "lines": [78, 78], "algorithm": "Ed25519", "what": "signature", "verdict": "vulnerable"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [628, 628], "algorithm": "Ed25519", "what": "key-generation", "verdict": "vulnerable"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [632, 632], "algorithm": "Ed25519", "what": "key", "verdict": "vulnerable"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [655, 655], "algorithm": "Ed25519", "what": "key", "verdict": "vulnerable"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [664, 664], "algorithm": "Ed25519", "what": "signature", "verdict": "vulnerable"},
{"component": "", "file": "app/updater/updater_windows.go", "lines": [324, 324], "algorithm": "unknown", "what": "certificate", "verdict": "vulnerable"}
]}
```