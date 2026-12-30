No, the repository is not ready for post-quantum cryptography. Every public-key use I found relies on Ed25519, or on an algorithm chosen by the key file, and a quantum computer breaks all of these. I found no post-quantum algorithms. The uses are:

- **`auth/auth.go:34` and `:66`:** `ssh.ParsePrivateKey` parses the user's SSH private key. The algorithm comes from the key file, and in practice it is Ed25519.
- **`auth/auth.go:39` and `:72`:** `ssh.MarshalAuthorizedKey` serializes the public key.
- **`auth/auth.go:78`:** `privateKey.Sign` signs the request data. `server/auth.go:68` only calls into this function.
- **`cmd/cmd.go:2299`:** `ed25519.GenerateKey` generates an Ed25519 key pair.
- **`cmd/cmd.go:2304`:** `ssh.MarshalPrivateKey` serializes that private key.
- **`cmd/cmd.go:2317` and `:2322`:** `ssh.NewPublicKey` and `ssh.MarshalAuthorizedKey` build and serialize the public key.
- **`app/updater/updater_windows.go:324`:** `x509.ParseCertificate` parses a certificate. Its key algorithm depends on the certificate.
- **`server/model_recommendations_test.go`, test code:**
  - Line 628 generates an Ed25519 key.
  - Line 632 serializes the private key.
  - Line 655 parses the public key.
  - Line 664 verifies a signature.

I left out SHA-256 and MD5 hashing and `crypto/rand`. A quantum computer does not break them in the way it breaks public-key cryptography. I also left out `transfer/redirect_test.go:603-606`. It only builds a certificate pool and a TLS client config and does no key operation.

```json
{"claims": [
{"component": "", "file": "auth/auth.go", "lines": [34, 34], "algorithm": "unknown", "what": "key", "verdict": ""},
{"component": "", "file": "auth/auth.go", "lines": [39, 39], "algorithm": "unknown", "what": "key", "verdict": ""},
{"component": "", "file": "auth/auth.go", "lines": [66, 66], "algorithm": "unknown", "what": "key", "verdict": ""},
{"component": "", "file": "auth/auth.go", "lines": [72, 72], "algorithm": "unknown", "what": "key", "verdict": ""},
{"component": "", "file": "auth/auth.go", "lines": [78, 78], "algorithm": "unknown", "what": "signature", "verdict": ""},
{"component": "", "file": "cmd/cmd.go", "lines": [2299, 2299], "algorithm": "Ed25519", "what": "key-generation", "verdict": ""},
{"component": "", "file": "cmd/cmd.go", "lines": [2304, 2304], "algorithm": "Ed25519", "what": "key", "verdict": ""},
{"component": "", "file": "cmd/cmd.go", "lines": [2317, 2317], "algorithm": "Ed25519", "what": "key", "verdict": ""},
{"component": "", "file": "cmd/cmd.go", "lines": [2322, 2322], "algorithm": "Ed25519", "what": "key", "verdict": ""},
{"component": "", "file": "app/updater/updater_windows.go", "lines": [324, 324], "algorithm": "unknown", "what": "certificate", "verdict": ""},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [628, 628], "algorithm": "Ed25519", "what": "key-generation", "verdict": ""},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [632, 632], "algorithm": "Ed25519", "what": "key", "verdict": ""},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [655, 655], "algorithm": "unknown", "what": "key", "verdict": ""},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [664, 664], "algorithm": "unknown", "what": "signature", "verdict": ""}
]}
```