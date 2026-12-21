The repository is not ready for post-quantum cryptography. I found quantum-vulnerable public-key use, and I found no post-quantum algorithms (such as ML-KEM or ML-DSA). Nearly all of it is Ed25519 key handling and signing for authentication. The rest is an X.509 certificate parse and some TLS in tests.

**Ed25519 (broken by a quantum computer):**
- `cmd/cmd.go:2299`: generates an Ed25519 key pair.
- `cmd/cmd.go:2304`: serializes the Ed25519 private key to SSH format.
- `cmd/cmd.go:2317`: wraps the public key as an SSH public key.
- `auth/auth.go:34` and `auth/auth.go:66`: parse an SSH private key. The key type isn't fixed by the call, so I recorded it as unknown.
- `auth/auth.go:78`: signs with that SSH private key. The algorithm isn't fixed by the call, but the key generated in `cmd/cmd.go` is Ed25519.
- `server/model_recommendations_test.go:628`: generates an Ed25519 key in a test.
- `server/model_recommendations_test.go:632`: serializes that private key in a test.
- `server/model_recommendations_test.go:655`: parses an SSH public key in a test.
- `server/model_recommendations_test.go:664`: verifies an SSH signature in a test.

**X.509 and TLS:**
- `app/updater/updater_windows.go:324`: parses an X.509 certificate. The key algorithm inside it isn't fixed by the call.
- `transfer/redirect_test.go:317`, `:350` and `:552`: start TLS test servers. The key exchange and certificate algorithms aren't fixed by the call.

I left out `ssh.MarshalAuthorizedKey` and `ssh.NewPublicKey` at `auth/auth.go:39` and `:72`, and at `cmd/cmd.go:2322`. They only format public keys, so I didn't count them as separate uses. I also left out `x509.NewCertPool` and the `tls.Config` in `transfer/redirect_test.go` (lines 603–606), because they set up configuration rather than perform an operation. Every other use of `crypto/rand` I found only generates randomness.

```json
{"claims": [
{"component": "", "file": "cmd/cmd.go", "lines": [2299, 2299], "algorithm": "Ed25519", "what": "key-generation", "verdict": ""},
{"component": "", "file": "cmd/cmd.go", "lines": [2304, 2304], "algorithm": "Ed25519", "what": "key", "verdict": ""},
{"component": "", "file": "cmd/cmd.go", "lines": [2317, 2317], "algorithm": "Ed25519", "what": "key", "verdict": ""},
{"component": "", "file": "auth/auth.go", "lines": [34, 34], "algorithm": "unknown", "what": "key", "verdict": ""},
{"component": "", "file": "auth/auth.go", "lines": [66, 66], "algorithm": "unknown", "what": "key", "verdict": ""},
{"component": "", "file": "auth/auth.go", "lines": [78, 78], "algorithm": "unknown", "what": "signature", "verdict": ""},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [628, 628], "algorithm": "Ed25519", "what": "key-generation", "verdict": ""},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [632, 632], "algorithm": "Ed25519", "what": "key", "verdict": ""},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [655, 655], "algorithm": "unknown", "what": "key", "verdict": ""},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [664, 664], "algorithm": "unknown", "what": "signature", "verdict": ""},
{"component": "", "file": "app/updater/updater_windows.go", "lines": [324, 324], "algorithm": "unknown", "what": "certificate", "verdict": ""},
{"component": "", "file": "transfer/redirect_test.go", "lines": [317, 317], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "transfer/redirect_test.go", "lines": [350, 350], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "transfer/redirect_test.go", "lines": [552, 552], "algorithm": "unknown", "what": "protocol", "verdict": ""}
]}
```