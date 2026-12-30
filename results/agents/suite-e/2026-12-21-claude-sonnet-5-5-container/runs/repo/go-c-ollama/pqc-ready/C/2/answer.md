The repository is not ready for post-quantum cryptography. It uses Ed25519 signatures and keys, and a quantum computer breaks those. The inventory reports no other quantum-vulnerable public-key use. My own grep over the Go files found three more Ed25519 call sites in `auth/auth.go` and `server/model_recommendations_test.go`. All of the vulnerable uses are Ed25519, which is an SSH-style identity key in `~/.ollama/id_ed25519`. The inventory scanner missed the `auth/auth.go` calls and the test-file parse. I added them from my own search.

**Quantum-vulnerable uses**
- `cmd/cmd.go:2299`: `ed25519.GenerateKey` creates the Ed25519 identity keypair. The scanner marks it reachable.
- `auth/auth.go:34`: `ssh.ParsePrivateKey` loads that Ed25519 key.
- `auth/auth.go:66`: `ssh.ParsePrivateKey` loads the key again before signing.
- `auth/auth.go:78`: `privateKey.Sign` makes the Ed25519 signature.
- `auth/auth.go:39` and `auth/auth.go:72`: `ssh.MarshalAuthorizedKey` serializes the Ed25519 public key.
- `server/model_recommendations_test.go:628`: `ed25519.GenerateKey` in a test. The scanner marks it unreachable.
- `server/model_recommendations_test.go:655`: `ssh.ParsePublicKey` in a test. This looks like it verifies a signature, but I didn't read the code to confirm the algorithm, so I've marked it unknown.

**Not counted**
- `app/updater/updater_windows.go:324` parses an x509 certificate. Parsing doesn't itself break under quantum attack, and I didn't check which key type the certificate uses. I've listed it as a certificate use with an unknown algorithm.
- `transfer/redirect_test.go:603` and `:606` build a test cert pool and TLS config. I didn't list them as uses.
- The other findings are SHA-256, MD5 and random-number generation. A quantum computer doesn't break those the way it breaks public-key schemes.

I found no RSA, ECDSA, ECDH or DH calls.

```json
{"claims": [
{"component":"","file":"cmd/cmd.go","lines":[2299,2299],"algorithm":"Ed25519","what":"key-generation","verdict":""},
{"component":"","file":"auth/auth.go","lines":[34,34],"algorithm":"Ed25519","what":"key","verdict":""},
{"component":"","file":"auth/auth.go","lines":[39,39],"algorithm":"Ed25519","what":"key","verdict":""},
{"component":"","file":"auth/auth.go","lines":[66,66],"algorithm":"Ed25519","what":"key","verdict":""},
{"component":"","file":"auth/auth.go","lines":[72,72],"algorithm":"Ed25519","what":"key","verdict":""},
{"component":"","file":"auth/auth.go","lines":[78,78],"algorithm":"Ed25519","what":"signature","verdict":""},
{"component":"","file":"server/model_recommendations_test.go","lines":[628,628],"algorithm":"Ed25519","what":"key-generation","verdict":""},
{"component":"","file":"server/model_recommendations_test.go","lines":[655,655],"algorithm":"unknown","what":"key","verdict":""},
{"component":"","file":"app/updater/updater_windows.go","lines":[324,324],"algorithm":"unknown","what":"certificate","verdict":""}
]}
```