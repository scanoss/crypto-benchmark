The repository is not ready for post-quantum cryptography. Every public-key use I found relies on Ed25519/SSH keys or X.509 certificates, and a quantum computer breaks all of them. I found no post-quantum algorithms. I searched the `.go` files for Go crypto and SSH calls (RSA, ECDSA, Ed25519, ECDH, X25519, x509, tls, ssh). I didn't read each file in full, so a use that my search patterns missed could still exist.

Uses found:
- **`auth/auth.go:34`** parses an SSH private key, which is Ed25519 in this project.
- **`auth/auth.go:39`** serializes the SSH public key.
- **`auth/auth.go:66`** parses an SSH private key.
- **`auth/auth.go:72`** serializes the SSH public key.
- **`auth/auth.go:78`** signs data with the SSH private key. I reported the algorithm as unknown here, because the call doesn't fix one.
- **`cmd/cmd.go:2299`** generates an Ed25519 key pair.
- **`cmd/cmd.go:2304`** serializes the private key.
- **`cmd/cmd.go:2317`** creates an SSH public key from the Ed25519 key.
- **`cmd/cmd.go:2322`** serializes the authorized-key public key.
- **`app/updater/updater_windows.go:324`** parses an X.509 certificate. The certificate's key algorithm isn't fixed by the call.
- **`server/model_recommendations_test.go:628`** (test) generates an Ed25519 key pair.
- **`server/model_recommendations_test.go:632`** (test) serializes the private key.
- **`server/model_recommendations_test.go:655`** (test) parses an SSH public key.
- **`server/model_recommendations_test.go:664`** (test) verifies a signature.
- **`transfer/redirect_test.go:606`** (test) opens a TLS client configuration. Key exchange and certificate algorithms come from the Go defaults.

I left out `x509.NewCertPool` at `transfer/redirect_test.go:603`, because it creates an empty pool and performs no cryptographic operation.

```json
{"claims": [
{"component":"","file":"auth/auth.go","lines":[34,34],"algorithm":"Ed25519","what":"key","verdict":""},
{"component":"","file":"auth/auth.go","lines":[39,39],"algorithm":"Ed25519","what":"key","verdict":""},
{"component":"","file":"auth/auth.go","lines":[66,66],"algorithm":"Ed25519","what":"key","verdict":""},
{"component":"","file":"auth/auth.go","lines":[72,72],"algorithm":"Ed25519","what":"key","verdict":""},
{"component":"","file":"auth/auth.go","lines":[78,78],"algorithm":"unknown","what":"signature","verdict":""},
{"component":"","file":"cmd/cmd.go","lines":[2299,2299],"algorithm":"Ed25519","what":"key-generation","verdict":""},
{"component":"","file":"cmd/cmd.go","lines":[2304,2304],"algorithm":"Ed25519","what":"key","verdict":""},
{"component":"","file":"cmd/cmd.go","lines":[2317,2317],"algorithm":"Ed25519","what":"key","verdict":""},
{"component":"","file":"cmd/cmd.go","lines":[2322,2322],"algorithm":"Ed25519","what":"key","verdict":""},
{"component":"","file":"app/updater/updater_windows.go","lines":[324,324],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"server/model_recommendations_test.go","lines":[628,628],"algorithm":"Ed25519","what":"key-generation","verdict":""},
{"component":"","file":"server/model_recommendations_test.go","lines":[632,632],"algorithm":"Ed25519","what":"key","verdict":""},
{"component":"","file":"server/model_recommendations_test.go","lines":[655,655],"algorithm":"unknown","what":"key","verdict":""},
{"component":"","file":"server/model_recommendations_test.go","lines":[664,664],"algorithm":"unknown","what":"signature","verdict":""},
{"component":"","file":"transfer/redirect_test.go","lines":[606,606],"algorithm":"unknown","what":"protocol","verdict":""}
]}
```