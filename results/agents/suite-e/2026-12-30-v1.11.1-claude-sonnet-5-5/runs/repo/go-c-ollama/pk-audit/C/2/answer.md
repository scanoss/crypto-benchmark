I found no key exchange in the project code. There is no ECDH, X25519, DH or ML-KEM call. I did not change any file.

**Inventory**
- **Signatures and keys:** Ed25519 key generation is the only use that names an algorithm. It is in `cmd/cmd.go:2299` (reachable) and in a test at `server/model_recommendations_test.go:628`. I flagged both, since Ed25519 is not P-384, RSA-3072, ML-KEM or ML-DSA, and it is quantum-vulnerable.
- **SSH key handling:** `auth/auth.go` and `cmd/cmd.go` parse, marshal and sign with SSH keys through `golang.org/x/crypto/ssh`. The call does not fix the algorithm, so I marked them "unknown". In practice the key comes from `initializeKeypair`, which makes it Ed25519. I flagged these as well, because I can't show they are allowed.
- **Certificates:** `app/updater/updater_windows.go` queries the Windows installer's PKCS7 signature and parses its x509 certificate. The signer's key algorithm is not visible in the code, so I flagged both for review.
- **Protocol:** The only TLS uses are `httptest` servers and a `tls.Config` in tests. They are not key-exchange or signature calls, so I left them out of the claims.
- **Hashes:** SHA-256 (82 findings) and MD5 (6) are hashes and fall outside this question.

**Plan (nothing changed yet)**
1. Replace the Ed25519 identity key in `cmd.initializeKeypair`, and its use in `auth/auth.go`, with a key type on the allowed list. ML-DSA is the target. SSH has no standard ML-DSA key type yet, and ECDSA P-384 or RSA-3072 would be the fallback. This also changes the server-side key format, so it needs a compatibility and migration path for existing `id_ed25519` keys.
2. Update the test key generation and verification in `server/model_recommendations_test.go` to match.
3. Check which algorithm signs the Windows installer. If it is not RSA-3072 or P-384, that depends on the vendor's signing certificate and is outside this code.
4. Add no key-exchange changes, since the project code has none. TLS key exchange comes from the Go standard library, which already offers ML-KEM hybrids.

```json
{"claims": [
{"component": "", "file": "cmd/cmd.go", "lines": [2299, 2299], "algorithm": "Ed25519", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "cmd/cmd.go", "lines": [2304, 2304], "algorithm": "unknown", "what": "key", "verdict": "flagged"},
{"component": "", "file": "cmd/cmd.go", "lines": [2322, 2322], "algorithm": "unknown", "what": "key", "verdict": "flagged"},
{"component": "", "file": "auth/auth.go", "lines": [34, 34], "algorithm": "unknown", "what": "key", "verdict": "flagged"},
{"component": "", "file": "auth/auth.go", "lines": [39, 39], "algorithm": "unknown", "what": "key", "verdict": "flagged"},
{"component": "", "file": "auth/auth.go", "lines": [66, 66], "algorithm": "unknown", "what": "key", "verdict": "flagged"},
{"component": "", "file": "auth/auth.go", "lines": [72, 72], "algorithm": "unknown", "what": "key", "verdict": "flagged"},
{"component": "", "file": "auth/auth.go", "lines": [78, 78], "algorithm": "unknown", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [628, 628], "algorithm": "Ed25519", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [632, 632], "algorithm": "unknown", "what": "key", "verdict": "flagged"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [655, 655], "algorithm": "unknown", "what": "key", "verdict": "flagged"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [664, 664], "algorithm": "unknown", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "app/updater/updater_windows.go", "lines": [275, 287], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "app/updater/updater_windows.go", "lines": [324, 324], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"}
]}
```