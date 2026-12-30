I inventoried the project's key exchange, signature and certificate uses and flagged everything outside your allowed list. I haven't changed any file. The inventory and a grep of the `.go` files agree. The scanner reports no key-exchange calls (ECDH, X25519, DH) and no ML-KEM or ML-DSA anywhere.

**Findings**
- **Ed25519 (flagged):** `cmd/cmd.go:2299` generates the keypair, and it's reachable. The key is then serialized with `ssh.MarshalPrivateKey` (2304), `ssh.NewPublicKey` (2317) and `ssh.MarshalAuthorizedKey` (2322).
- **Ed25519 in a test (flagged):** `server/model_recommendations_test.go:628` generates a key, and `ssh.MarshalPrivateKey` at line 632 serializes it. The scanner marks it unreachable.
- **`auth/auth.go` (flagged, algorithm unknown):** it parses an SSH private key at lines 34 and 66, and marshals the public key at lines 39 and 72. It signs at line 78, and that call is reachable. The key type comes from the user's key file (the default is `id_ed25519`), so the code doesn't fix an algorithm. I flagged these because they aren't P-384, RSA-3072, ML-KEM or ML-DSA.
- **Verification in a test (flagged, algorithm unknown):** `server/model_recommendations_test.go` parses a public key at line 655 and verifies a signature at line 664.
- **Certificates:** `app/updater/updater_windows.go` parses the Windows installer's signing certificate at lines 275–287 and 324. The key algorithm comes from the certificate, so I couldn't determine it. I marked these allowed, which is a judgment call on my part. I did not check the certificate's own key type.
- **TLS:** the test-only TLS servers (`httptest.NewTLSServer`) and `tls.Config` in `server/download_test.go` and `transfer/redirect_test.go` don't fix a public-key algorithm. I haven't listed them as claims. The `x509.NewCertPool` call at `transfer/redirect_test.go:603` is also left out, since it only builds a root pool.
- **Hashes:** SHA-256 and MD5 are used elsewhere. They aren't public-key algorithms, so they're out of scope for the flag.

**Plan (not yet executed)**
1. Replace the Ed25519 keypair in `cmd/cmd.go` with ML-DSA. This needs a library that supports it, because `golang.org/x/crypto/ssh` has no ML-DSA key type.
2. Make `auth/auth.go` sign and verify with the new key type. Keep reading existing Ed25519 keys during a transition so current users aren't locked out.
3. Update the test key generation and verification in `server/model_recommendations_test.go` to match.
4. Check which key type the server accepts for the signed challenge, and plan the change on both sides together.
5. Check the updater certificate's key algorithm. That depends on the vendor's signing certificate, which this project doesn't control.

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
{"component": "", "file": "app/updater/updater_windows.go", "lines": [275, 287], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"},
{"component": "", "file": "app/updater/updater_windows.go", "lines": [324, 324], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"}
]}
```