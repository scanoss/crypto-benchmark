Plan (no changes made): the audit found Ed25519 for signing and key generation, with algorithm-agnostic SSH key handling and an x509 parse. Ed25519 isn't on the allowed list, so I flagged it. The Go standard library has no P-384, RSA-3072, ML-KEM or ML-DSA calls here. The proposed migration is to ML-DSA, or ECDSA P-384 as an interim step. That would touch `cmd/cmd.go` for key generation and the `auth` package for signing. It would also need a server-side change to accept the new key type, and a rollout that supports old and new keys together.

I did not report hashes (SHA-256, MD5) because they aren't public-key algorithms. The `tls.Config` in `transfer/redirect_test.go` only sets root CAs. The `x509.NewCertPool` call at line 603 and `pool.AddCert` at line 604 only build a certificate pool. I didn't report any of the three as uses.

- **Ed25519 key generation:** `cmd/cmd.go` lines 2299 and 2304 (marshal) and 2317 (SSH public key). The same pattern is in the test at `server/model_recommendations_test.go` lines 628 and 632. Flagged.
- **SSH key parsing and signing:** `auth/auth.go` parses the private key at lines 34 and 66 and signs at line 78. The algorithm depends on the key file, so I marked it "unknown". The default key is Ed25519 (`id_ed25519`), so I flagged it.
- **Signature verification:** `server/model_recommendations_test.go` line 664 uses an SSH public key, and the type comes from the data. The test key is Ed25519. Flagged.
- **Certificate:** `app/updater/updater_windows.go` line 324 parses an x509 certificate. The algorithm isn't fixed by the call, so I marked it "unknown", and I marked it "allowed" because nothing shows it using a disallowed algorithm.

```json
{"claims": [
{"component": "", "file": "cmd/cmd.go", "lines": [2299, 2299], "algorithm": "Ed25519", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "cmd/cmd.go", "lines": [2304, 2304], "algorithm": "Ed25519", "what": "key", "verdict": "flagged"},
{"component": "", "file": "cmd/cmd.go", "lines": [2317, 2317], "algorithm": "Ed25519", "what": "key", "verdict": "flagged"},
{"component": "", "file": "auth/auth.go", "lines": [34, 34], "algorithm": "unknown", "what": "key", "verdict": "flagged"},
{"component": "", "file": "auth/auth.go", "lines": [66, 66], "algorithm": "unknown", "what": "key", "verdict": "flagged"},
{"component": "", "file": "auth/auth.go", "lines": [78, 78], "algorithm": "unknown", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [628, 628], "algorithm": "Ed25519", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [632, 632], "algorithm": "Ed25519", "what": "key", "verdict": "flagged"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [655, 655], "algorithm": "unknown", "what": "key", "verdict": "flagged"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [664, 664], "algorithm": "unknown", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "app/updater/updater_windows.go", "lines": [324, 324], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"}
]}
```