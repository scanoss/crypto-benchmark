I found two public-key algorithm uses that are flagged. One is Ed25519, which the scanner reports directly. The other is the SSH key handling, whose key type is inferred. Nothing in the project is P-384, RSA-3072, ML-KEM or ML-DSA, so none of the findings count as allowed on algorithm grounds. I haven't changed any files.

**Inventory**
- **Key exchange:** the scanner found none. The only protocol findings are `httptest.NewTLSServer` and one `tls.Config`, all in tests, and none of them fixes a key-exchange group.
- **Signatures:**
  - `cmd/cmd.go:2299` generates an Ed25519 keypair. It is reachable and flagged.
  - `server/model_recommendations_test.go:628` also generates an Ed25519 key. It is in a test and flagged.
  - `auth/auth.go:78` signs with `ssh.Signer.Sign`. The key type comes from the key file, so the scanner reports no algorithm. `cmd.go` generates these keys as Ed25519, so I flagged it on that inference.
  - `server/model_recommendations_test.go:664` verifies with `ssh.PublicKey.Verify`. It has the same unknown key type and is flagged.
- **SSH key parsing and serialization:**
  - `auth/auth.go:34`, `:39`, `:66` and `:72`
  - `cmd/cmd.go:2304` and `:2322`
  - `server/model_recommendations_test.go:632` and `:655`
  - I flagged all of these because they handle the same SSH/Ed25519 keys.
- **Certificates:** `app/updater/updater_windows.go:275` and `:324` parse the Windows installer's Authenticode signer certificate. The key algorithm comes from Microsoft's certificate, not from this project, so I marked them allowed. They should be re-checked when signature verification is migrated.

**Plan (not executed)**
1. Decide the target. ML-DSA would replace the Ed25519 identity key. P-384 ECDSA is the interim option.
2. Update `initializeKeypair` in `cmd/cmd.go` and `auth/auth.go` together. They need a key format that SSH tooling can still read, and existing `id_ed25519` keys need a migration path.
3. Update the server-side verification that matches these keys. That includes the test in `server/model_recommendations_test.go` and whatever service checks the signatures.
4. Keep the updater's certificate parsing as is, and check the signer certificate's algorithm if it changes.
5. Add tests for the new key type, then remove the Ed25519 paths.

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
{"component": "", "file": "app/updater/updater_windows.go", "lines": [275, 287], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"},
{"component": "", "file": "app/updater/updater_windows.go", "lines": [324, 324], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"}
]}
```