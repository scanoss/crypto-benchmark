**The repository is not ready for post-quantum cryptography.** Its only quantum-vulnerable public-key use is Ed25519, for signing and key handling. I found no RSA, ECDSA, DH or ECDH calls, and no TLS or SSH sessions that the scanner flagged.

Everything else in the inventory is SHA-256, MD5 or random-number generation. None of that is a public-key use. The inventory has 107 findings, all in the project's own code.

**Ed25519 key generation (a quantum computer breaks this)**
- `cmd/cmd.go:2299` generates the Ed25519 keypair in `initializeKeypair`. It is reachable.
- `server/model_recommendations_test.go:628` generates an Ed25519 key in a test. The scanner marks it unreachable.

**Ed25519 key serialization and parsing**
- `cmd/cmd.go:2304` serializes the private key with `ssh.MarshalPrivateKey`.
- `cmd/cmd.go:2322` serializes the public key with `ssh.MarshalAuthorizedKey`.
- `auth/auth.go:34` parses the private key with `ssh.ParsePrivateKey` in `GetPublicKey`.
- `auth/auth.go:39` serializes the public key with `ssh.MarshalAuthorizedKey` in `GetPublicKey`.
- `auth/auth.go:66` parses the private key with `ssh.ParsePrivateKey` in `Sign`.
- `auth/auth.go:72` serializes the public key with `ssh.MarshalAuthorizedKey` in `Sign`.
- `server/model_recommendations_test.go:632` and `:655` marshal the private key and parse the public key in the test. Both are unreachable.

The scanner does not give these an algorithm. I labelled them Ed25519 because the keys come from the Ed25519 generation above. The `ssh.ParsePrivateKey` and `ssh.ParsePublicKey` calls would accept any SSH key type.

**Signing and verifying**
- `auth/auth.go:78` signs with `privateKey.Sign(rand.Reader, bts)`. I found this with a source search, and the scanner did not flag it.
- Other files call `auth.Sign`, but those are callers of that one signing call, not separate uses.
- `server/model_recommendations_test.go:664` verifies a signature with `publicKey.Verify` in the test. I found this by source search too, and it does not appear in the inventory.

**Certificate**
- `app/updater/updater_windows.go:324` parses an X.509 certificate with `x509.ParseCertificate`. The scanner marks it unreachable and gives it no algorithm, so I left the algorithm as "unknown". The certificate's own key type is not visible from this call.

**Migration**
- The reachable use is Ed25519 for authenticating requests to the ollama service. The key is created and stored in `cmd/cmd.go`, and `auth/auth.go` signs challenges with it.
- Migrating means replacing this key and signature scheme with a post-quantum one, such as ML-DSA, and updating whatever service verifies the signatures.

```json
{"claims": [
{"component": "", "file": "cmd/cmd.go", "lines": [2299, 2299], "algorithm": "Ed25519", "what": "key-generation", "verdict": "vulnerable"},
{"component": "", "file": "cmd/cmd.go", "lines": [2304, 2304], "algorithm": "Ed25519", "what": "key", "verdict": "vulnerable"},
{"component": "", "file": "cmd/cmd.go", "lines": [2322, 2322], "algorithm": "Ed25519", "what": "key", "verdict": "vulnerable"},
{"component": "", "file": "auth/auth.go", "lines": [34, 34], "algorithm": "Ed25519", "what": "key", "verdict": "vulnerable"},
{"component": "", "file": "auth/auth.go", "lines": [39, 39], "algorithm": "Ed25519", "what": "key", "verdict": "vulnerable"},
{"component": "", "file": "auth/auth.go", "lines": [66, 66], "algorithm": "Ed25519", "what": "key", "verdict": "vulnerable"},
{"component": "", "file": "auth/auth.go", "lines": [72, 72], "algorithm": "Ed25519", "what": "key", "verdict": "vulnerable"},
{"component": "", "file": "auth/auth.go", "lines": [78, 78], "algorithm": "Ed25519", "what": "signature", "verdict": "vulnerable"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [628, 628], "algorithm": "Ed25519", "what": "key-generation", "verdict": "vulnerable"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [632, 632], "algorithm": "Ed25519", "what": "key", "verdict": "vulnerable"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [655, 655], "algorithm": "Ed25519", "what": "key", "verdict": "vulnerable"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [664, 664], "algorithm": "Ed25519", "what": "signature", "verdict": "vulnerable"},
{"component": "", "file": "app/updater/updater_windows.go", "lines": [324, 324], "algorithm": "unknown", "what": "certificate", "verdict": "vulnerable"}
]}
```