**Plan (nothing has been changed).** The project's own Go code uses no key exchange. It uses Ed25519 for SSH keys and signatures, and it parses one X.509 certificate. Ed25519 is not on the allowed list, so I flagged every Ed25519 use. I did not run a build or tests.

What I found:
- **Key generation:** `cmd/cmd.go:2299` generates an Ed25519 key. Lines 2304–2322 marshal it as an SSH private and public key. This is the real key-creation path and is flagged.
- **Signing:** `auth/auth.go:78` signs with the key loaded from `~/.ollama/id_ed25519`. The inventory does not name the algorithm for this call. The file name and the Ed25519 key generation point to Ed25519. Flagged.
- **Key parsing:** `auth/auth.go:34` and `auth/auth.go:66` parse that same SSH private key. The algorithm follows the file, so they are flagged as Ed25519.
- **Test code:** `server/model_recommendations_test.go:628` generates an Ed25519 key. Line 664 verifies an SSH signature. Both are flagged.
- **Certificate:** `app/updater/updater_windows.go:324` parses an X.509 certificate. Its key algorithm depends on the certificate, so I marked it "allowed" and the algorithm as unknown. The inventory marks this call unreachable.
- **Test TLS:** `transfer/redirect_test.go:603–606` builds a certificate pool and a TLS config with no key algorithm of its own. I did not report these as uses.

Migration plan:
1. Choose a replacement for the Ed25519 identity key. Of the allowed algorithms, only ML-DSA (post-quantum) and ECDSA P-384 fit signatures. SSH-style key files do not support ML-DSA yet, so that choice has to come first.
2. Change `cmd/cmd.go` (`initializeKeypair`) to generate the new key type and update the `id_ed25519` file name and the `defaultPrivateKey` constant in `auth/auth.go`.
3. Update the server that verifies these signatures. Keep Ed25519 verification during a transition so existing users' keys still work.
4. Update the test helpers in `server/model_recommendations_test.go` to match.
5. Check which algorithms the Windows updater's certificate uses.

```json
{"claims": [
{"component": "", "file": "cmd/cmd.go", "lines": [2299, 2299], "algorithm": "Ed25519", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "cmd/cmd.go", "lines": [2304, 2304], "algorithm": "Ed25519", "what": "key", "verdict": "flagged"},
{"component": "", "file": "cmd/cmd.go", "lines": [2317, 2317], "algorithm": "Ed25519", "what": "key", "verdict": "flagged"},
{"component": "", "file": "auth/auth.go", "lines": [34, 34], "algorithm": "Ed25519", "what": "key", "verdict": "flagged"},
{"component": "", "file": "auth/auth.go", "lines": [66, 66], "algorithm": "Ed25519", "what": "key", "verdict": "flagged"},
{"component": "", "file": "auth/auth.go", "lines": [78, 78], "algorithm": "Ed25519", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [628, 628], "algorithm": "Ed25519", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [632, 632], "algorithm": "Ed25519", "what": "key", "verdict": "flagged"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [655, 655], "algorithm": "Ed25519", "what": "key", "verdict": "flagged"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [664, 664], "algorithm": "Ed25519", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "app/updater/updater_windows.go", "lines": [324, 324], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"}
]}
```