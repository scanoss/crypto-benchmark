**No, the repository is not ready for post-quantum cryptography.** Every public-key use I found is Ed25519, which a quantum computer breaks. It appears in SSH key handling, request signing and test code.

I found no RSA, ECDSA, ECDH or DH calls. I did not check whether any of these paths could switch to a post-quantum algorithm.

Uses of Ed25519 that a quantum computer breaks:
- **`cmd/cmd.go:2299`**: `ed25519.GenerateKey` creates the `~/.ollama/id_ed25519` keypair. The scanner marks this as reachable.
- **`cmd/cmd.go:2304`**: serializes the private key with `ssh.MarshalPrivateKey`.
- **`cmd/cmd.go:2317`**: wraps the public key with `ssh.NewPublicKey`.
- **`auth/auth.go:34`**: parses the SSH private key, which is Ed25519 in the default setup.
- **`auth/auth.go:66`**: parses the SSH private key again in `Sign`.
- **`auth/auth.go:78`**: signs the request data with the private key (`privateKey.Sign`). This is the main use of the key.
- **`server/model_recommendations_test.go:628`**: generates an Ed25519 key in a test.
- **`server/model_recommendations_test.go:655`**: parses the SSH public key in the same test.
- **`server/model_recommendations_test.go:664`**: verifies an Ed25519 signature in the same test.

I left these out of the list:
- **`app/updater/updater_windows.go:324`**: this parses an X.509 certificate. The key type isn't fixed in the code and the scanner marks it unreachable, so I did not claim it.
- **`transfer/redirect_test.go:603-606`**: a TLS configuration with a certificate pool in a test. It creates no key and performs no signature, so I did not claim it.
- **Hashes and random numbers**: the SHA-256, MD5 and random-number findings are not public-key cryptography. SHA-256 is not broken by a quantum computer. MD5 is already weak for classical reasons.

In `auth/auth.go`, the `ssh.MarshalAuthorizedKey` calls at lines 39 and 72 only format the public key, so I left them out.

```json
{"claims": [
{"component": "", "file": "cmd/cmd.go", "lines": [2299, 2299], "algorithm": "Ed25519", "what": "key-generation", "verdict": "vulnerable"},
{"component": "", "file": "cmd/cmd.go", "lines": [2304, 2304], "algorithm": "Ed25519", "what": "key", "verdict": "vulnerable"},
{"component": "", "file": "cmd/cmd.go", "lines": [2317, 2317], "algorithm": "Ed25519", "what": "key", "verdict": "vulnerable"},
{"component": "", "file": "auth/auth.go", "lines": [34, 34], "algorithm": "Ed25519", "what": "key", "verdict": "vulnerable"},
{"component": "", "file": "auth/auth.go", "lines": [66, 66], "algorithm": "Ed25519", "what": "key", "verdict": "vulnerable"},
{"component": "", "file": "auth/auth.go", "lines": [78, 78], "algorithm": "Ed25519", "what": "signature", "verdict": "vulnerable"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [628, 628], "algorithm": "Ed25519", "what": "key-generation", "verdict": "vulnerable"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [655, 655], "algorithm": "Ed25519", "what": "key", "verdict": "vulnerable"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [664, 664], "algorithm": "Ed25519", "what": "signature", "verdict": "vulnerable"}
]}
```