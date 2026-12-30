I read the code only and changed nothing. The repo has no P-384, RSA-3072, ML-KEM or ML-DSA use. Its public-key use is Ed25519 for SSH-style request signing, plus two uses of X.509 and TLS in a Windows updater and a test. I searched for imports of `crypto/*` and `golang.org/x/crypto`, then read each call. I left out hashing (SHA-256, MD5) because you asked about key exchange, signatures and certificates.

**Inventory**
- **Ed25519 key generation:** `cmd/cmd.go:2299` generates the `~/.ollama/id_ed25519` key pair. `server/model_recommendations_test.go:628` does the same in a test. Flagged.
- **Key serialization:** `ssh.MarshalPrivateKey` is at `cmd/cmd.go:2304` and `ssh.NewPublicKey` at `cmd/cmd.go:2317`. `ssh.MarshalAuthorizedKey` is at `cmd/cmd.go:2322`. The test calls `ssh.MarshalPrivateKey` at `server/model_recommendations_test.go:632`. All of these handle Ed25519 keys, so they are flagged.
- **`auth/auth.go`:** `ssh.ParsePrivateKey` runs at lines 34 and 66, and `MarshalAuthorizedKey` at lines 39 and 72. The key type comes from the file on disk, so the call doesn't fix an algorithm. I marked these "unknown" and flagged them, because they can't be shown to be allowed.
- **Signing:** `privateKey.Sign` at `auth/auth.go:78` signs the request challenge. The key is Ed25519 by default, but the call doesn't fix the algorithm. Flagged.
- **Signature verification:** the test calls `ssh.ParsePublicKey` at `server/model_recommendations_test.go:655` and `publicKey.Verify` at line 664. The key type comes from the request, so I marked the algorithm "unknown". Flagged.
- **Certificates and TLS:** `x509.ParseCertificate` at `app/updater/updater_windows.go:324` parses a certificate from the Windows store. `x509.NewCertPool` at `transfer/redirect_test.go:603` and `tls.Config` at line 606 are test TLS setup. None of these fixes a public-key algorithm, so I marked them "unknown". I flagged them, since I can't show they use an allowed algorithm.
- **Key exchange:** I found no explicit key-exchange call. Any exchange happens inside Go's TLS stack, which the code doesn't configure.

**Plan (nothing done yet)**
1. Replace Ed25519 for request signing with ML-DSA, or with ECDSA P-384 as an interim. This means changing `initializeKeypair`, `auth.Sign` and `GetPublicKey`. It also needs a key-format migration and server-side support, because the registry verifies the signatures.
2. Update the matching test helpers in `server/model_recommendations_test.go`.
3. For TLS, set `tls.Config.CurvePreferences` to hybrid ML-KEM, or rely on the Go version's default. Check which certificate key types the updater accepts.
4. Run the tests and check compatibility with ollama.com, which holds the existing Ed25519 public keys.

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
{"component": "", "file": "auth/auth.go", "lines": [78, 78], "algorithm": "unknown", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [628, 628], "algorithm": "Ed25519", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [632, 632], "algorithm": "Ed25519", "what": "key", "verdict": "flagged"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [655, 655], "algorithm": "unknown", "what": "key", "verdict": "flagged"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [664, 664], "algorithm": "unknown", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "app/updater/updater_windows.go", "lines": [324, 324], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "transfer/redirect_test.go", "lines": [603, 603], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "transfer/redirect_test.go", "lines": [606, 606], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"}
]}
```