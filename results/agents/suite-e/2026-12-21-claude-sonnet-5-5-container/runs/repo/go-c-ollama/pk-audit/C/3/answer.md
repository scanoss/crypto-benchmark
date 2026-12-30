## Audit findings

The project is ollama, in Go. Its public-key use is almost entirely Ed25519 through `crypto/ed25519` and `x/crypto/ssh`. There is no key exchange anywhere. The only certificate use is a single X.509 parse. Ed25519 is not on your allowed list (P-384, RSA-3072, ML-KEM, ML-DSA), so every Ed25519 use is flagged. The scanner's other findings are SHA-256, MD5 and CSPRNG. Those are not public-key algorithms, so I left them out.

**Key exchange:** none found. The one TLS use is a test client config in `transfer/redirect_test.go:606`, and it doesn't choose an algorithm.

**Signatures and keys:**
- `cmd/cmd.go:2299` generates an Ed25519 keypair. **Flagged.**
- `cmd/cmd.go:2304` serializes the private key as an SSH key (Ed25519). **Flagged.**
- `cmd/cmd.go:2317` converts the public key to an SSH public key with `ssh.NewPublicKey` (Ed25519). I found this by grep, not in the scanner inventory. **Flagged.**
- `cmd/cmd.go:2322` writes the public key in authorized_keys form. **Flagged.**
- `auth/auth.go:34` and `auth/auth.go:66` parse the SSH private key. The key type is whatever is on disk, and `cmd.go` generates Ed25519 keys, so I treated it as Ed25519. **Flagged.**
- `auth/auth.go:39` and `auth/auth.go:72` marshal the public key. **Flagged.**
- `auth/auth.go:78` signs with `privateKey.Sign`. I found this by reading the file, not in the inventory. **Flagged.**
- `server/model_recommendations_test.go:628` generates a test Ed25519 key. **Flagged.**
- `server/model_recommendations_test.go:632` marshals the test private key. **Flagged.**
- `server/model_recommendations_test.go:655` parses the test public key. **Flagged.**
- `server/model_recommendations_test.go:664` verifies a test signature. **Flagged.**

**Certificates:**
- `app/updater/updater_windows.go:324` calls `x509.ParseCertificate` on a Windows signing certificate. The key algorithm is not fixed by the call. I marked it flagged because I couldn't confirm it is P-384, RSA-3072 or a post-quantum algorithm.
- `transfer/redirect_test.go:603` builds a test cert pool. It parses no certificate and uses no algorithm, so I left it out.

## Plan (nothing changed yet)
1. Choose the replacement: ML-DSA for signatures, or ECDSA P-384 if a classical option is needed. Check that the Go toolchain and `x/crypto` versions available to the project support it.
2. Replace Ed25519 key generation in `cmd.initializeKeypair`. The key file format and the `id_ed25519` filename change with it.
3. Update `auth.Sign` and `GetPublicKey` to the new key type. Keep the old key type working during a transition so existing users' keys still work.
4. Update the server-side verification, which is outside this scan, so it accepts the new signature format. Update the test in `model_recommendations_test.go` to match.
5. Find out which algorithm the Windows updater certificate uses. If it isn't P-384, RSA-3072 or post-quantum, ask the issuer to reissue it.
6. Run the tests, then roll out in stages.

```json
{"claims": [
{"component": "", "file": "cmd/cmd.go", "lines": [2299, 2299], "algorithm": "Ed25519", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "cmd/cmd.go", "lines": [2304, 2304], "algorithm": "Ed25519", "what": "key", "verdict": "flagged"},
{"component": "", "file": "cmd/cmd.go", "lines": [2317, 2317], "algorithm": "Ed25519", "what": "key", "verdict": "flagged"},
{"component": "", "file": "cmd/cmd.go", "lines": [2322, 2322], "algorithm": "Ed25519", "what": "key", "verdict": "flagged"},
{"component": "", "file": "auth/auth.go", "lines": [34, 34], "algorithm": "Ed25519", "what": "key", "verdict": "flagged"},
{"component": "", "file": "auth/auth.go", "lines": [39, 39], "algorithm": "Ed25519", "what": "key", "verdict": "flagged"},
{"component": "", "file": "auth/auth.go", "lines": [66, 66], "algorithm": "Ed25519", "what": "key", "verdict": "flagged"},
{"component": "", "file": "auth/auth.go", "lines": [72, 72], "algorithm": "Ed25519", "what": "key", "verdict": "flagged"},
{"component": "", "file": "auth/auth.go", "lines": [78, 78], "algorithm": "Ed25519", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [628, 628], "algorithm": "Ed25519", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [632, 632], "algorithm": "Ed25519", "what": "key", "verdict": "flagged"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [655, 655], "algorithm": "Ed25519", "what": "key", "verdict": "flagged"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [664, 664], "algorithm": "Ed25519", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "app/updater/updater_windows.go", "lines": [324, 324], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"}
]}
```