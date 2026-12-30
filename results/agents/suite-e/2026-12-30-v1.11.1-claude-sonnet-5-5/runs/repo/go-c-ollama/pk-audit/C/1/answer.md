I found no ML-KEM, ML-DSA, P-384 or RSA-3072 use in this repo, so every public-key use below is flagged. Key exchange appears only through TLS in test code. The scanner reports only 4 signature findings and 2 certificate findings. The MD5 and SHA-256 hash findings aren't public-key algorithms, so I left them out.

**Inventory**
- **Ed25519 (flagged, quantum-vulnerable):**
  - `cmd/cmd.go:2299` generates the keypair in `initializeKeypair`. This one is reachable.
  - `server/model_recommendations_test.go:628` generates a test key.
- **SSH keys and signatures (algorithm unknown, flagged):**
  - The code goes through `golang.org/x/crypto/ssh` and doesn't fix a key type, so the algorithm depends on the key file.
  - `auth/auth.go:78` signs and is reachable.
  - `auth/auth.go:34`, `auth/auth.go:66`, `cmd/cmd.go:2304` and `server/model_recommendations_test.go:632` parse or serialize private keys.
  - `auth/auth.go:39`, `auth/auth.go:72` and `cmd/cmd.go:2322` marshal public keys.
  - `server/model_recommendations_test.go:655` parses a public key, and `server/model_recommendations_test.go:664` verifies a signature. Both are in test code.
  - In practice `cmd.go` creates Ed25519 keys, so these are probably Ed25519 too. The scanner doesn't confirm that.
- **Certificates (algorithm unknown, flagged):**
  - `app/updater/updater_windows.go:275-287` reads the PKCS7 signature of the Windows installer.
  - `app/updater/updater_windows.go:324` parses the signer's X.509 certificate.
  - Both are reachable. The signing algorithm comes from the installer's certificate, not from this code.
- **TLS, not claimed:** `httptest.NewTLSServer` is used in `server/download_test.go` and `transfer/redirect_test.go`, and `transfer/redirect_test.go:606` builds a `tls.Config`. All of it is test code, and the code doesn't fix a key-exchange group or certificate algorithm, so I didn't make claims for it.

**Plan (nothing changed yet)**
1. Confirm which key types the SSH key files and the installer certificate actually use. Do this by inspecting a real key file and the installer's signer certificate.
2. Decide what replaces Ed25519 for the ollama identity key, which is used to sign requests. The candidates are ML-DSA or a hybrid scheme. That choice is limited by `x/crypto/ssh` and by what the server accepts.
3. Update `initializeKeypair` in `cmd/cmd.go`, then `auth/auth.go`, then the test fixtures that match them.
4. Keep the Windows updater check as it is. It depends on the signer's certificate chain, so it can only change when the vendor re-signs with a new algorithm.
5. Add a test that rejects any key type outside the allowed set.

```json
{"claims": [
{"component": "", "file": "cmd/cmd.go", "lines": [2299, 2299], "algorithm": "Ed25519", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [628, 628], "algorithm": "Ed25519", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "auth/auth.go", "lines": [78, 78], "algorithm": "unknown", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [664, 664], "algorithm": "unknown", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "auth/auth.go", "lines": [34, 34], "algorithm": "unknown", "what": "key", "verdict": "flagged"},
{"component": "", "file": "auth/auth.go", "lines": [39, 39], "algorithm": "unknown", "what": "key", "verdict": "flagged"},
{"component": "", "file": "auth/auth.go", "lines": [66, 66], "algorithm": "unknown", "what": "key", "verdict": "flagged"},
{"component": "", "file": "auth/auth.go", "lines": [72, 72], "algorithm": "unknown", "what": "key", "verdict": "flagged"},
{"component": "", "file": "cmd/cmd.go", "lines": [2304, 2304], "algorithm": "unknown", "what": "key", "verdict": "flagged"},
{"component": "", "file": "cmd/cmd.go", "lines": [2322, 2322], "algorithm": "unknown", "what": "key", "verdict": "flagged"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [632, 632], "algorithm": "unknown", "what": "key", "verdict": "flagged"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [655, 655], "algorithm": "unknown", "what": "key", "verdict": "flagged"},
{"component": "", "file": "app/updater/updater_windows.go", "lines": [275, 287], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "app/updater/updater_windows.go", "lines": [324, 324], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"}
]}
```