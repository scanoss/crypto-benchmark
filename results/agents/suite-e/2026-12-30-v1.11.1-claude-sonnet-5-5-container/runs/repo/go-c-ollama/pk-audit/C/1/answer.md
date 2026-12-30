I took the inventory as given and didn't open the source files myself. No files were changed.

**Inventory (Go files only; hashes and CSPRNG calls are not public-key uses)**

| Area | Where | Algorithm | Verdict |
|---|---|---|---|
| Key generation | `cmd/cmd.go:2299` | Ed25519 | flagged |
| Private key serialization | `cmd/cmd.go:2304` | Ed25519 (SSH format) | flagged |
| Public key serialization | `cmd/cmd.go:2322` | Ed25519 (SSH format) | flagged |
| Key parsing and serialization | `auth/auth.go:34, 39, 66, 72` | Key type not fixed by the call | flagged, because it can't be shown to be P-384, RSA-3072, ML-KEM or ML-DSA |
| Signing | `auth/auth.go:78` | Key type not fixed by the call | flagged, same reason |
| Test key generation, serialization, parsing and verification | `server/model_recommendations_test.go:628, 632, 655, 664` | Ed25519 for generation and serialization; not fixed for parse and verify | flagged |
| Certificate handling | `app/updater/updater_windows.go:275-287, 324` | Not fixed (Windows Authenticode signer certificate) | flagged, because the key algorithm and size can't be confirmed |
| TLS test servers | `server/download_test.go:41, 144` and `transfer/redirect_test.go:317, 350, 552, 606` | Not fixed (Go defaults) | allowed, because the project picks no public-key algorithm |

I found no key exchange (ECDH, X25519, DH) calls and no ML-KEM or ML-DSA use. The scanner reports the three verify, parse and sign paths as having no algorithm, so I treated them as unconfirmed rather than compliant.

**Plan (nothing changed yet)**
1. Confirm what key types `auth/auth.go` reads in practice. The key it reads is the Ed25519 key that `cmd/cmd.go` generates, so these calls are very likely Ed25519 too.
2. Replace Ed25519 key generation and signing with ML-DSA. If the SSH-format key and the server's verification must stay compatible, add ECDSA P-384 as an interim option.
3. Check the Windows updater's signer certificate. Require RSA-3072 or P-384 at minimum, and move to ML-DSA when the vendor supports it.
4. Update the test keys in `server/model_recommendations_test.go` to match the new scheme.
5. Add tests that fail if any other public-key algorithm shows up.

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
{"component": "", "file": "app/updater/updater_windows.go", "lines": [324, 324], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "server/download_test.go", "lines": [41, 48], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"},
{"component": "", "file": "server/download_test.go", "lines": [144, 147], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"},
{"component": "", "file": "transfer/redirect_test.go", "lines": [317, 322], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"},
{"component": "", "file": "transfer/redirect_test.go", "lines": [350, 363], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"},
{"component": "", "file": "transfer/redirect_test.go", "lines": [552, 554], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"},
{"component": "", "file": "transfer/redirect_test.go", "lines": [606, 606], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"}
]}
```