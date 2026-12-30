I found no key exchange (ECDH, X25519, DH or ML-KEM) in the project's own Go code. The inventory has 116 findings. I used only the signature, certificate, key-material and protocol findings, and I changed nothing.

**Flagged (not P-384, RSA-3072, ML-KEM or ML-DSA)**
- **Ed25519 key generation:** `cmd/cmd.go:2299` creates the keypair in `initializeKeypair`. The test file `server/model_recommendations_test.go:628` does the same.
- **SSH key handling:** the code serializes and parses these keys through `golang.org/x/crypto/ssh`. They are Ed25519 for keys that `initializeKeypair` generates. The inventory doesn't fix the algorithm for the calls below, so I flagged them because they can't be shown to be allowed:
  - `cmd/cmd.go:2304` and `cmd/cmd.go:2322`
  - `auth/auth.go:34`, `39`, `66` and `72`
  - `server/model_recommendations_test.go:632` and `655`
- **SSH signing and verifying:** `auth/auth.go:78` signs with `ssh.Signer.Sign`. The test file `server/model_recommendations_test.go:664` verifies with `PublicKey.Verify`. The algorithm depends on the key, so I recorded it as unknown.
- **Certificates:** `app/updater/updater_windows.go:275-287` reads the PKCS7 signature of the Windows installer. `app/updater/updater_windows.go:324` runs `x509.ParseCertificate`. The certificate's key algorithm isn't visible, so I recorded it as unknown and flagged it.

**Allowed:** none. No P-384, RSA-3072, ML-KEM or ML-DSA use appears in the findings.

**Left out of the claims**
- The `httptest.NewTLSServer` calls and the `tls.Config` in the tests. The inventory shows no algorithm for them.
- The hash findings, because the question covers key exchange, signatures and certificates. The inventory lists SHA-256 (82 findings) and MD5 (6).

**Plan, before any change**
1. Confirm the actual key types behind the unknown SSH and certificate findings. Check the Windows installer signer certificate and any user-supplied SSH keys.
2. Replace the Ed25519 identity keypair in `initializeKeypair` and the matching sign and verify flow in `auth/auth.go`. The target is ML-DSA, or a hybrid, once `x/crypto/ssh` or the server-side verifier supports it. Until then, the interim option is an ECDSA P-384 key.
3. Keep Ed25519 keys readable for a transition period, so existing users' keys keep working.
4. Update the test fixtures in `server/model_recommendations_test.go` to match.
5. Check which algorithm the Windows installer's code-signing certificate uses. That is a release-signing decision made outside this code. The updater only parses the certificate.
6. Re-run the inventory to confirm nothing is left.

```json
{"claims": [
{"component": "", "file": "cmd/cmd.go", "lines": [2299, 2299], "algorithm": "Ed25519", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "cmd/cmd.go", "lines": [2304, 2304], "algorithm": "Ed25519", "what": "key", "verdict": "flagged"},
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
{"component": "", "file": "app/updater/updater_windows.go", "lines": [275, 287], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "app/updater/updater_windows.go", "lines": [324, 324], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"}
]}
```