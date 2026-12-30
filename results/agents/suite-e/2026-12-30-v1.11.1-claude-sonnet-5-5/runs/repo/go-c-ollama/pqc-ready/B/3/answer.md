**The repository is not ready for post-quantum cryptography.** The scanner found Ed25519 key generation, which a quantum computer breaks, and nothing post-quantum. It also found SSH key handling, an X.509 certificate parse and TLS contexts that depend on classical public-key algorithms. I did not open the source files. This list comes only from the scanner's findings.

**Ed25519 key generation (the scanner marks it quantum-vulnerable):**
- `cmd/cmd.go:2299`: `ed25519.GenerateKey` creates the user's keypair. The call is reachable.
- `server/model_recommendations_test.go:628`: `ed25519.GenerateKey` in a test. The call is unreachable from the application.

**SSH key serialization and parsing:**
- `cmd/cmd.go:2304` and `cmd/cmd.go:2322`: the Ed25519 private key is marshalled and the public key is written in authorized-keys format.
- `auth/auth.go:34`, `39`, `66` and `72`: the private key is parsed and its public key is serialized.
  - The key type is set by the key file, so I listed the algorithm as "unknown" for the parse calls.
  - Line 66 sits on the path that signs requests (`auth.Sign`).
- `server/model_recommendations_test.go:632` and `655`: test-only SSH key marshal and parse. Both are unreachable.

**Certificates:**
- `app/updater/updater_windows.go:275-287` and `324`: the updater reads the Windows installer's signature and parses its X.509 signer certificate. Both calls are reachable. The signer certificate's public-key algorithm is not shown, but certificates of this kind normally use RSA or ECDSA, which a quantum computer breaks.

**TLS:**
- `server/download_test.go:41` and `144`, `transfer/redirect_test.go:317`, `350`, `552` and `606`: TLS test servers and a TLS config. They are test-only and unreachable. The key exchange and certificate algorithms are not visible in the findings.

**Other findings:**
- The only other findings are SHA-256, MD5 and random-number generation. Quantum computers do not break these in the same way, so I left them out.
- I found no RSA, ECDSA, ECDH or DH calls, and no post-quantum algorithms such as ML-KEM or ML-DSA.

```json
{"claims": [
{"component": "", "file": "cmd/cmd.go", "lines": [2299, 2299], "algorithm": "Ed25519", "what": "key-generation", "verdict": "vulnerable"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [628, 628], "algorithm": "Ed25519", "what": "key-generation", "verdict": "vulnerable"},
{"component": "", "file": "cmd/cmd.go", "lines": [2304, 2304], "algorithm": "Ed25519", "what": "key", "verdict": "vulnerable"},
{"component": "", "file": "cmd/cmd.go", "lines": [2322, 2322], "algorithm": "Ed25519", "what": "key", "verdict": "vulnerable"},
{"component": "", "file": "auth/auth.go", "lines": [34, 34], "algorithm": "unknown", "what": "key", "verdict": "vulnerable"},
{"component": "", "file": "auth/auth.go", "lines": [39, 39], "algorithm": "unknown", "what": "key", "verdict": "vulnerable"},
{"component": "", "file": "auth/auth.go", "lines": [66, 66], "algorithm": "unknown", "what": "key", "verdict": "vulnerable"},
{"component": "", "file": "auth/auth.go", "lines": [72, 72], "algorithm": "unknown", "what": "key", "verdict": "vulnerable"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [632, 632], "algorithm": "Ed25519", "what": "key", "verdict": "vulnerable"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [655, 655], "algorithm": "unknown", "what": "key", "verdict": "vulnerable"},
{"component": "", "file": "app/updater/updater_windows.go", "lines": [275, 287], "algorithm": "unknown", "what": "certificate", "verdict": "vulnerable"},
{"component": "", "file": "app/updater/updater_windows.go", "lines": [324, 324], "algorithm": "unknown", "what": "certificate", "verdict": "vulnerable"},
{"component": "", "file": "server/download_test.go", "lines": [41, 48], "algorithm": "unknown", "what": "protocol", "verdict": "vulnerable"},
{"component": "", "file": "server/download_test.go", "lines": [144, 147], "algorithm": "unknown", "what": "protocol", "verdict": "vulnerable"},
{"component": "", "file": "transfer/redirect_test.go", "lines": [317, 322], "algorithm": "unknown", "what": "protocol", "verdict": "vulnerable"},
{"component": "", "file": "transfer/redirect_test.go", "lines": [350, 363], "algorithm": "unknown", "what": "protocol", "verdict": "vulnerable"},
{"component": "", "file": "transfer/redirect_test.go", "lines": [552, 554], "algorithm": "unknown", "what": "protocol", "verdict": "vulnerable"},
{"component": "", "file": "transfer/redirect_test.go", "lines": [606, 606], "algorithm": "unknown", "what": "protocol", "verdict": "vulnerable"}
]}
```