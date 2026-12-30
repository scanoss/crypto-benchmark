**Audit result.** The project is ollama. The inventory shows no key exchange. Its public-key uses are Ed25519 key generation, SSH key handling and one X.509 certificate parse. Ed25519 isn't P-384, RSA-3072, ML-KEM or ML-DSA, so I flagged it. The SSH key and certificate calls don't fix an algorithm. I flagged those too, because they can't be shown to be allowed. The hash findings (SHA-256 and MD5) aren't public-key algorithms, so I left them out.

**Findings**
- `cmd/cmd.go:2299` generates an Ed25519 key in `initializeKeypair`. It is reachable. **Flagged.**
- `cmd/cmd.go:2304` and `cmd/cmd.go:2322` serialize that key as an SSH private key and an authorized public key. The algorithm is Ed25519 in practice, but the call itself doesn't fix it. **Flagged.**
- `auth/auth.go:34`, `auth/auth.go:39`, `auth/auth.go:66` and `auth/auth.go:72` parse a private SSH key and marshal its public key. These calls accept any key type. They are reachable through `auth.Sign` and `GetPublicKey`. **Flagged** as unknown.
- `app/updater/updater_windows.go:324` parses an X.509 certificate. It is unreachable, and the key algorithm isn't fixed. **Flagged** as unknown.
- `server/model_recommendations_test.go:628`, `632` and `655` are test code. They generate an Ed25519 key, marshal it and parse an SSH public key. They are unreachable. **Flagged**, as a lower priority.

**Plan (nothing changed yet)**
1. Replace Ed25519 in `initializeKeypair` and `auth/auth.go` with ML-DSA. For a classical option, use ECDSA P-384. The SSH key format and the server-side check of the authorized key must change together. Existing user keys need a migration path.
2. Check which key types the certificate at `updater_windows.go:324` can hold. Require P-384, RSA-3072 or ML-DSA in the updater's signing chain.
3. Update the test fixtures to the new key type.
4. Add a test that rejects any other key algorithm.
5. Review the dependency `golang.org/x/crypto/ssh` for support of the chosen algorithms before changing code.

```json
{"claims": [
{"component": "", "file": "cmd/cmd.go", "lines": [2299, 2299], "algorithm": "Ed25519", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "cmd/cmd.go", "lines": [2304, 2304], "algorithm": "unknown", "what": "key", "verdict": "flagged"},
{"component": "", "file": "cmd/cmd.go", "lines": [2322, 2322], "algorithm": "unknown", "what": "key", "verdict": "flagged"},
{"component": "", "file": "auth/auth.go", "lines": [34, 34], "algorithm": "unknown", "what": "key", "verdict": "flagged"},
{"component": "", "file": "auth/auth.go", "lines": [39, 39], "algorithm": "unknown", "what": "key", "verdict": "flagged"},
{"component": "", "file": "auth/auth.go", "lines": [66, 66], "algorithm": "unknown", "what": "key", "verdict": "flagged"},
{"component": "", "file": "auth/auth.go", "lines": [72, 72], "algorithm": "unknown", "what": "key", "verdict": "flagged"},
{"component": "", "file": "app/updater/updater_windows.go", "lines": [324, 324], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [628, 628], "algorithm": "Ed25519", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [632, 632], "algorithm": "unknown", "what": "key", "verdict": "flagged"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [655, 655], "algorithm": "unknown", "what": "key", "verdict": "flagged"}
]}
```