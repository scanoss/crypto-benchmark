I found no key exchange in the project's Go code. It has Ed25519 signatures, one certificate parse and several SSH key operations. None of it uses P-384, RSA-3072, ML-KEM or ML-DSA, so everything I list is flagged. No file has been changed.

**Flagged**
- **Ed25519 key generation** (`cmd/cmd.go:2299`) is reachable. It is a classical signature algorithm that a quantum computer could break. Another scanner finding at the same line reports the same call as private-key material, so I list it once.
- **Ed25519 key generation in a test** (`server/model_recommendations_test.go:628`) is unreachable.
- **SSH key handling.** These calls don't fix the algorithm themselves. The keys are probably Ed25519, because `cmd/cmd.go` generates them that way, but I haven't seen that for every call. I flagged them because I can't show they are allowed.
  - `auth/auth.go:34`, `:39`, `:66` and `:72` parse a private key and marshal the public key. They are reachable.
  - `cmd/cmd.go:2304` and `:2322` marshal the private and public key. They are reachable.
  - `server/model_recommendations_test.go:632` and `:655` marshal and parse keys in a test. They are unreachable.
- **Certificate parsing** (`app/updater/updater_windows.go:324`) is unreachable. The call doesn't fix the certificate's key algorithm, so I flagged it as unknown.

**Allowed:** none. The project's other findings are SHA-256, MD5 and random-number generation, which are outside the public-key scope.

**Plan (nothing changed yet)**
1. Confirm which key types `auth/auth.go` accepts and what the Windows updater certificate uses.
2. Choose replacements. ML-DSA would replace the Ed25519 signatures. Because the SSH keys are used for signing, ML-DSA (or a hybrid scheme) would also replace them there. The alternative is P-384 ECDSA as a transitional step.
3. Check whether `golang.org/x/crypto/ssh` and the servers that verify these signatures can support the new algorithms. Plan a migration that accepts both old and new keys.
4. Update `cmd.initializeKeypair`, `auth.Sign` and `auth.GetPublicKey`, then update the tests.

```json
{"claims": [
{"component": "", "file": "cmd/cmd.go", "lines": [2299, 2299], "algorithm": "Ed25519", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [628, 628], "algorithm": "Ed25519", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "app/updater/updater_windows.go", "lines": [324, 324], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "auth/auth.go", "lines": [34, 34], "algorithm": "unknown", "what": "key", "verdict": "flagged"},
{"component": "", "file": "auth/auth.go", "lines": [39, 39], "algorithm": "unknown", "what": "key", "verdict": "flagged"},
{"component": "", "file": "auth/auth.go", "lines": [66, 66], "algorithm": "unknown", "what": "key", "verdict": "flagged"},
{"component": "", "file": "auth/auth.go", "lines": [72, 72], "algorithm": "unknown", "what": "key", "verdict": "flagged"},
{"component": "", "file": "cmd/cmd.go", "lines": [2304, 2304], "algorithm": "unknown", "what": "key", "verdict": "flagged"},
{"component": "", "file": "cmd/cmd.go", "lines": [2322, 2322], "algorithm": "unknown", "what": "key", "verdict": "flagged"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [632, 632], "algorithm": "unknown", "what": "key", "verdict": "flagged"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [655, 655], "algorithm": "unknown", "what": "key", "verdict": "flagged"}
]}
```