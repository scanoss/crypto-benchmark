I audited the repository from the scanner inventory and a grep for signing and TLS calls. I changed no files. The plan is at the end.

**Flagged: Ed25519 is not P-384, RSA-3072, ML-KEM or ML-DSA.**
- `cmd/cmd.go:2299` generates the Ed25519 keypair in `initializeKeypair`. It is reachable.
- `cmd/cmd.go:2304` serializes that private key as an SSH key, and line 2322 writes the SSH authorized public key. I flagged these because they handle Ed25519 key material. The scanner doesn't name an algorithm for them.
- `server/model_recommendations_test.go:628` generates an Ed25519 key in a test, and line 632 serializes it. Line 655 parses the SSH public key. Line 664 verifies a signature with it.
- `auth/auth.go:34` and `:66` parse the SSH private key. Line 78 signs with it in `auth.Sign`, which is used for request authentication. The key type isn't fixed in code. It is Ed25519 in practice, because `cmd.go` generates the key, but a user-supplied key of another type would also be accepted. I flagged these as "unknown". Lines 39 and 72 marshal the authorized public key and are flagged on the same basis.

**Allowed or out of scope**
- `app/updater/updater_windows.go:324` parses an X.509 certificate (Windows updater signature check). The certificate's key algorithm isn't fixed in code, and the scanner marks the call unreachable. I marked it allowed, but its key type is unverified.
- `transfer/redirect_test.go:603-606` builds a cert pool and a `tls.Config` in a test. The scanner didn't list these as findings. I left them out of the claims because they fix no algorithm and perform no key exchange.
- The inventory has no key-exchange findings. TLS uses Go defaults, so the key-exchange groups aren't set in the project's code.
- The remaining hash findings (SHA-256 and MD5) and the CSPRNG findings aren't public-key algorithms, so I left them out.

**Plan (nothing changed yet)**
1. Decide whether the SSH identity key stays Ed25519, or moves to ECDSA P-384 or ML-DSA. The `ssh` library has no ML-DSA support, so this needs a protocol change.
2. If it changes, update `initializeKeypair` and the test generator together. Keep `auth.Sign` able to read existing Ed25519 keys while users migrate.
3. Check that the server accepts both key types during the transition.
4. Constrain `auth.Sign` and `GetPublicKey` to approved key types, so a user-supplied non-approved key is rejected.
5. Inspect the updater's certificate chain for its key algorithm, and add a TLS group preference for ML-KEM hybrids if the Go version supports it.
6. Run the tests.

```json
{"claims": [
{"component": "", "file": "cmd/cmd.go", "lines": [2299, 2299], "algorithm": "Ed25519", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "cmd/cmd.go", "lines": [2304, 2304], "algorithm": "Ed25519", "what": "key", "verdict": "flagged"},
{"component": "", "file": "cmd/cmd.go", "lines": [2322, 2322], "algorithm": "Ed25519", "what": "key", "verdict": "flagged"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [628, 628], "algorithm": "Ed25519", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [632, 632], "algorithm": "Ed25519", "what": "key", "verdict": "flagged"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [655, 655], "algorithm": "Ed25519", "what": "key", "verdict": "flagged"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [664, 664], "algorithm": "Ed25519", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "auth/auth.go", "lines": [34, 34], "algorithm": "unknown", "what": "key", "verdict": "flagged"},
{"component": "", "file": "auth/auth.go", "lines": [39, 39], "algorithm": "unknown", "what": "key", "verdict": "flagged"},
{"component": "", "file": "auth/auth.go", "lines": [66, 66], "algorithm": "unknown", "what": "key", "verdict": "flagged"},
{"component": "", "file": "auth/auth.go", "lines": [72, 72], "algorithm": "unknown", "what": "key", "verdict": "flagged"},
{"component": "", "file": "auth/auth.go", "lines": [78, 78], "algorithm": "unknown", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "app/updater/updater_windows.go", "lines": [324, 324], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"}
]}
```