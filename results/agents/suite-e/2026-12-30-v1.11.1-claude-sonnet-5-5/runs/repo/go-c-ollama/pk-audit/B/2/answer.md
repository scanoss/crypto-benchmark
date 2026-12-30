I found no explicit key-exchange calls. The inventory has Ed25519 signatures and keys, SSH key handling, and certificate parsing. I did not change any files.

**Flagged.** Ed25519 is not on the allowed list (P-384, RSA-3072, ML-KEM, ML-DSA).
- `cmd/cmd.go:2299` generates an Ed25519 key. This is the main keypair for the app.
- `server/model_recommendations_test.go:628` generates an Ed25519 key in a test.

**Flagged because the algorithm can't be confirmed.** These calls take whatever key type is supplied, so I can't show they are P-384 or RSA-3072. I treated that as flagged until it is checked.
- `auth/auth.go:78` signs with an SSH signer.
- `server/model_recommendations_test.go:664` verifies an SSH signature in a test.
- `auth/auth.go:34, 39, 66, 72` and `cmd/cmd.go:2304, 2322` parse or serialize SSH keys.
- `server/model_recommendations_test.go:632, 655` do the same in a test.
- `app/updater/updater_windows.go:275-287` and `:324` read the Windows installer's signing certificate and parse it as X.509.

**Not reported.** The `httptest.NewTLSServer` calls and the `tls.Config` in the test files open TLS test servers but fix no algorithm. The hashes (SHA-256, MD5) are not public-key algorithms. I left both out.

**Plan (nothing changed yet):**
1. Replace the Ed25519 keypair in `cmd/cmd.go` and `auth/auth.go` with ML-DSA once Go and the SSH libraries support it. In the meantime, use ECDSA P-384 for signatures. The auth protocol needs a compatibility and migration path, since existing users' `id_ed25519` keys and the server-side verification depend on it.
2. Check which key types the SSH signing and verification paths accept, and restrict them to P-384, RSA-3072 or ML-DSA.
3. Check the Windows updater certificate's signature algorithm. The Windows trust store controls that algorithm, not this project.
4. Update the test fixtures to match whatever algorithm replaces Ed25519.
5. Re-run the inventory to confirm nothing is left flagged.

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
{"component": "", "file": "cmd/cmd.go", "lines": [2304, 2304], "algorithm": "Ed25519", "what": "key", "verdict": "flagged"},
{"component": "", "file": "cmd/cmd.go", "lines": [2322, 2322], "algorithm": "Ed25519", "what": "key", "verdict": "flagged"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [632, 632], "algorithm": "Ed25519", "what": "key", "verdict": "flagged"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [655, 655], "algorithm": "unknown", "what": "key", "verdict": "flagged"},
{"component": "", "file": "app/updater/updater_windows.go", "lines": [275, 287], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "app/updater/updater_windows.go", "lines": [324, 324], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"}
]}
```