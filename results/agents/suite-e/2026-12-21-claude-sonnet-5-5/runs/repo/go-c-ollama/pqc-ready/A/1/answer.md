The repository is not ready for post-quantum cryptography. Every public-key use I found is classical and quantum-breakable: Ed25519 and SSH keys, plus one X.509 certificate parse and one TLS client config. I found no post-quantum algorithms. I could only search with Grep, so I did not inspect the sources in full. The `ssh.ParsePrivateKey` key type is set by the user's key file, which I could not see, so I recorded those uses as Ed25519 on the basis of the key the code generates.

- **`cmd/cmd.go:2299`** generates an Ed25519 key pair.
- **`cmd/cmd.go:2304`** serializes the Ed25519 private key to SSH format.
- **`cmd/cmd.go:2317`** wraps the Ed25519 public key as an SSH public key.
- **`auth/auth.go:34` and `auth/auth.go:66`** parse an SSH private key.
- **`auth/auth.go:78`** signs with that SSH private key. This is the single signing primitive; the other `auth.Sign(...)` call sites (such as `api/client.go:89`) go through it.
- **`app/updater/updater_windows.go:324`** parses an X.509 certificate. Its key algorithm is not fixed by the call.
- **`server/model_recommendations_test.go:628`** generates an Ed25519 key pair in a test.
- **`server/model_recommendations_test.go:632`** serializes that key in a test.
- **`server/model_recommendations_test.go:655`** parses an SSH public key in a test.
- **`server/model_recommendations_test.go:664`** verifies an SSH signature in a test.
- **`transfer/redirect_test.go:606`** builds a TLS client config in a test, and **`transfer/redirect_test.go:603`** creates an X.509 certificate pool for it. TLS key exchange and signatures are classical, but the call does not fix an algorithm.

I left out `ssh.MarshalAuthorizedKey` at `auth/auth.go:39` and `auth/auth.go:72`, and at `cmd/cmd.go:2322`. They only format an already-parsed public key.

```json
{"claims": [
{"component": "", "file": "cmd/cmd.go", "lines": [2299, 2299], "algorithm": "Ed25519", "what": "key-generation", "verdict": ""},
{"component": "", "file": "cmd/cmd.go", "lines": [2304, 2304], "algorithm": "Ed25519", "what": "key", "verdict": ""},
{"component": "", "file": "cmd/cmd.go", "lines": [2317, 2317], "algorithm": "Ed25519", "what": "key", "verdict": ""},
{"component": "", "file": "auth/auth.go", "lines": [34, 34], "algorithm": "Ed25519", "what": "key", "verdict": ""},
{"component": "", "file": "auth/auth.go", "lines": [66, 66], "algorithm": "Ed25519", "what": "key", "verdict": ""},
{"component": "", "file": "auth/auth.go", "lines": [78, 78], "algorithm": "Ed25519", "what": "signature", "verdict": ""},
{"component": "", "file": "app/updater/updater_windows.go", "lines": [324, 324], "algorithm": "unknown", "what": "certificate", "verdict": ""},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [628, 628], "algorithm": "Ed25519", "what": "key-generation", "verdict": ""},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [632, 632], "algorithm": "Ed25519", "what": "key", "verdict": ""},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [655, 655], "algorithm": "unknown", "what": "key", "verdict": ""},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [664, 664], "algorithm": "unknown", "what": "signature", "verdict": ""},
{"component": "", "file": "transfer/redirect_test.go", "lines": [603, 603], "algorithm": "unknown", "what": "certificate", "verdict": ""},
{"component": "", "file": "transfer/redirect_test.go", "lines": [606, 606], "algorithm": "unknown", "what": "protocol", "verdict": ""}
]}
```