No, the repository is not ready for post-quantum cryptography. It uses Ed25519 and X.509/TLS, which a quantum computer breaks, and it has no post-quantum algorithms. I searched all Go files for the standard Go crypto packages and for `golang.org/x/crypto/ssh`. I also searched for a few third-party crypto libraries and found none. I read the matching lines in `auth/auth.go`, `server/model_recommendations_test.go` and `transfer/redirect_test.go` in context. I read the other matches only as one-line grep hits.

Quantum-vulnerable uses found:

- **`cmd/cmd.go:2299`**: generates an Ed25519 key pair (`ed25519.GenerateKey`) for the Ollama identity key.
- **`cmd/cmd.go:2304`**: serializes the Ed25519 private key to OpenSSH format (`ssh.MarshalPrivateKey`).
- **`cmd/cmd.go:2317`**: builds an SSH public key from the Ed25519 key (`ssh.NewPublicKey`).
- **`cmd/cmd.go:2322`**: serializes the SSH public key (`ssh.MarshalAuthorizedKey`).
- **`auth/auth.go:34`**: parses the SSH private key from disk (`ssh.ParsePrivateKey`). Its algorithm is set by the key file, which is Ed25519 when the app generated it.
- **`auth/auth.go:39`**: serializes the public key (`ssh.MarshalAuthorizedKey`).
- **`auth/auth.go:66`**: parses the private key again, in `Sign` (`ssh.ParsePrivateKey`).
- **`auth/auth.go:72`**: serializes the public key again, in `Sign` (`ssh.MarshalAuthorizedKey`).
- **`auth/auth.go:80`**: signs request data with the SSH key (`privateKey.Sign`). This is Ed25519 for the generated key.
- **`app/updater/updater_windows.go:324`**: parses an X.509 certificate (`x509.ParseCertificate`). Certificates of this kind are signed with RSA or ECDSA.
- **`server/model_recommendations_test.go:628`** (test): generates an Ed25519 key.
- **`server/model_recommendations_test.go:632`** (test): serializes the private key.
- **`server/model_recommendations_test.go:655`** (test): parses an SSH public key.
- **`server/model_recommendations_test.go:664`** (test): verifies an SSH signature.
- **`transfer/redirect_test.go:603`** (test): creates an X.509 certificate pool. Line 606 sets a TLS client config. I did not list these as separate uses.

```json
{"claims": [
{"component":"","file":"cmd/cmd.go","lines":[2299,2299],"algorithm":"Ed25519","what":"key-generation","verdict":""},
{"component":"","file":"cmd/cmd.go","lines":[2304,2304],"algorithm":"Ed25519","what":"key","verdict":""},
{"component":"","file":"cmd/cmd.go","lines":[2317,2317],"algorithm":"Ed25519","what":"key","verdict":""},
{"component":"","file":"cmd/cmd.go","lines":[2322,2322],"algorithm":"Ed25519","what":"key","verdict":""},
{"component":"","file":"auth/auth.go","lines":[34,34],"algorithm":"unknown","what":"key","verdict":""},
{"component":"","file":"auth/auth.go","lines":[39,39],"algorithm":"unknown","what":"key","verdict":""},
{"component":"","file":"auth/auth.go","lines":[66,66],"algorithm":"unknown","what":"key","verdict":""},
{"component":"","file":"auth/auth.go","lines":[72,72],"algorithm":"unknown","what":"key","verdict":""},
{"component":"","file":"auth/auth.go","lines":[80,80],"algorithm":"unknown","what":"signature","verdict":""},
{"component":"","file":"app/updater/updater_windows.go","lines":[324,324],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"server/model_recommendations_test.go","lines":[628,628],"algorithm":"Ed25519","what":"key-generation","verdict":""},
{"component":"","file":"server/model_recommendations_test.go","lines":[632,632],"algorithm":"Ed25519","what":"key","verdict":""},
{"component":"","file":"server/model_recommendations_test.go","lines":[655,655],"algorithm":"unknown","what":"key","verdict":""},
{"component":"","file":"server/model_recommendations_test.go","lines":[664,664],"algorithm":"unknown","what":"signature","verdict":""}
]}
```