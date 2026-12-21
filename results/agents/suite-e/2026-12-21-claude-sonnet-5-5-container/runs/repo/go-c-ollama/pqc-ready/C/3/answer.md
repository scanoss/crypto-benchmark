No, the repository isn't ready for post-quantum cryptography. It uses Ed25519 and X.509 certificates, and a quantum computer breaks both. It uses no post-quantum algorithms. I found every use below by searching the Go source and reading the matching lines.

Everything else the scanner found is SHA-256, MD5 or random-number generation. Those aren't public-key cryptography, so I left them out.

**Ed25519 (SSH keys)**
- `cmd/cmd.go:2299`: `ed25519.GenerateKey` creates the `~/.ollama/id_ed25519` keypair.
- `cmd/cmd.go:2304`: `ssh.MarshalPrivateKey` serializes that private key.
- `cmd/cmd.go:2317`: `ssh.NewPublicKey` wraps the public key.
- `auth/auth.go:34`: `ssh.ParsePrivateKey` loads the private key.
- `auth/auth.go:66`: `ssh.ParsePrivateKey` loads the private key again in a second function.
- `auth/auth.go:78`: `privateKey.Sign` signs data with the key. I didn't check which algorithm the loaded key uses, but the key `cmd.go` generates is Ed25519.
- `server/model_recommendations_test.go:628`: a test generates an Ed25519 key.
- `server/model_recommendations_test.go:632`: the test serializes that key.
- `server/model_recommendations_test.go:655`: the test parses a public key.
- `server/model_recommendations_test.go:664`: the test verifies a signature with that public key.

**X.509 certificates**
- `app/updater/updater_windows.go:324`: `x509.ParseCertificate` parses a certificate. I didn't check which key algorithm it carries, though it is probably RSA or ECDSA.
- `transfer/redirect_test.go:603` and `:606`: the test builds a certificate pool and a TLS client config. The TLS negotiation behind it would use quantum-vulnerable key exchange. I've listed these as protocol uses, not as a specific algorithm.

I left out `ssh.MarshalAuthorizedKey` and `ssh.NewPublicKey` at the other lines. They only encode public keys.

**Reachability.** The scanner marks the `cmd/cmd.go` key generation as reachable. It marks the test key generation as unreachable.

```json
{"claims": [
{"component": "", "file": "cmd/cmd.go", "lines": [2299, 2299], "algorithm": "Ed25519", "what": "key-generation", "verdict": ""},
{"component": "", "file": "cmd/cmd.go", "lines": [2304, 2304], "algorithm": "Ed25519", "what": "key", "verdict": ""},
{"component": "", "file": "cmd/cmd.go", "lines": [2317, 2317], "algorithm": "Ed25519", "what": "key", "verdict": ""},
{"component": "", "file": "auth/auth.go", "lines": [34, 34], "algorithm": "unknown", "what": "key", "verdict": ""},
{"component": "", "file": "auth/auth.go", "lines": [66, 66], "algorithm": "unknown", "what": "key", "verdict": ""},
{"component": "", "file": "auth/auth.go", "lines": [78, 78], "algorithm": "unknown", "what": "signature", "verdict": ""},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [628, 628], "algorithm": "Ed25519", "what": "key-generation", "verdict": ""},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [632, 632], "algorithm": "Ed25519", "what": "key", "verdict": ""},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [655, 655], "algorithm": "unknown", "what": "key", "verdict": ""},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [664, 664], "algorithm": "unknown", "what": "signature", "verdict": ""},
{"component": "", "file": "app/updater/updater_windows.go", "lines": [324, 324], "algorithm": "unknown", "what": "certificate", "verdict": ""},
{"component": "", "file": "transfer/redirect_test.go", "lines": [606, 606], "algorithm": "unknown", "what": "protocol", "verdict": ""}
]}
```