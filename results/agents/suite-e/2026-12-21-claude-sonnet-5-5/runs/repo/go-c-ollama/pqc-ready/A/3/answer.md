**The repository is not ready for post-quantum cryptography.** Every public-key use I found is quantum-vulnerable (Ed25519, X.509/TLS). I found no post-quantum algorithms. I searched the Go source with pattern matches on crypto imports and calls, so a use that those patterns missed would not appear here.

Quantum-vulnerable uses:
- **`auth/auth.go:34` and `auth/auth.go:66`:** `ssh.ParsePrivateKey` parses the user's SSH private key. Judging by the `id_ed25519` key path in `cmd/cmd.go`, this is Ed25519.
- **`auth/auth.go:39` and `auth/auth.go:72`:** `ssh.MarshalAuthorizedKey` serializes the public key.
- **`auth/auth.go:78`:** `privateKey.Sign` produces the signature that other code in the repo calls through `auth.Sign`. The key type isn't fixed in this call.
- **`cmd/cmd.go:2299`:** `ed25519.GenerateKey` generates the Ed25519 key pair.
- **`cmd/cmd.go:2304`:** `ssh.MarshalPrivateKey` serializes the Ed25519 private key.
- **`cmd/cmd.go:2317`:** `ssh.NewPublicKey` wraps the Ed25519 public key.
- **`cmd/cmd.go:2322`:** `ssh.MarshalAuthorizedKey` serializes the public key.
- **`app/updater/updater_windows.go:324`:** `x509.ParseCertificate` parses a certificate. Its key algorithm isn't fixed here.
- **Tests:**
  - `server/model_recommendations_test.go:628`: `ed25519.GenerateKey`.
  - `server/model_recommendations_test.go:632`: `ssh.MarshalPrivateKey`.
  - `server/model_recommendations_test.go:655`: `ssh.ParsePublicKey`.
  - `server/model_recommendations_test.go:664`: `publicKey.Verify` checks the signature.
  - `transfer/redirect_test.go:603`: `x509.NewCertPool`.
  - `transfer/redirect_test.go:606`: `tls.Config` for a TLS client.

I left out the other `auth.Sign(...)` callers (for example `api/client.go:89` and `server/auth.go:68`). They call the wrapper in `auth/auth.go`, so the signing operation is already counted at `auth/auth.go:78`.

```json
{"claims": [
{"component": "", "file": "auth/auth.go", "lines": [34, 34], "algorithm": "Ed25519", "what": "key", "verdict": "vulnerable"},
{"component": "", "file": "auth/auth.go", "lines": [39, 39], "algorithm": "Ed25519", "what": "key", "verdict": "vulnerable"},
{"component": "", "file": "auth/auth.go", "lines": [66, 66], "algorithm": "Ed25519", "what": "key", "verdict": "vulnerable"},
{"component": "", "file": "auth/auth.go", "lines": [72, 72], "algorithm": "Ed25519", "what": "key", "verdict": "vulnerable"},
{"component": "", "file": "auth/auth.go", "lines": [78, 78], "algorithm": "Ed25519", "what": "signature", "verdict": "vulnerable"},
{"component": "", "file": "cmd/cmd.go", "lines": [2299, 2299], "algorithm": "Ed25519", "what": "key-generation", "verdict": "vulnerable"},
{"component": "", "file": "cmd/cmd.go", "lines": [2304, 2304], "algorithm": "Ed25519", "what": "key", "verdict": "vulnerable"},
{"component": "", "file": "cmd/cmd.go", "lines": [2317, 2317], "algorithm": "Ed25519", "what": "key", "verdict": "vulnerable"},
{"component": "", "file": "cmd/cmd.go", "lines": [2322, 2322], "algorithm": "Ed25519", "what": "key", "verdict": "vulnerable"},
{"component": "", "file": "app/updater/updater_windows.go", "lines": [324, 324], "algorithm": "unknown", "what": "certificate", "verdict": "vulnerable"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [628, 628], "algorithm": "Ed25519", "what": "key-generation", "verdict": "vulnerable"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [632, 632], "algorithm": "Ed25519", "what": "key", "verdict": "vulnerable"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [655, 655], "algorithm": "Ed25519", "what": "key", "verdict": "vulnerable"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [664, 664], "algorithm": "Ed25519", "what": "signature", "verdict": "vulnerable"},
{"component": "", "file": "transfer/redirect_test.go", "lines": [603, 603], "algorithm": "unknown", "what": "certificate", "verdict": "vulnerable"},
{"component": "", "file": "transfer/redirect_test.go", "lines": [606, 606], "algorithm": "unknown", "what": "protocol", "verdict": "vulnerable"}
]}
```