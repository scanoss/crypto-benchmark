The repository is not ready for post-quantum cryptography. It uses Ed25519 keys and signatures, X.509 parsing and TLS, and a quantum computer breaks all of these. I found no post-quantum algorithms. I checked the scanner's inventory and then grepped the Go files for the relevant imports and calls.

Uses of quantum-vulnerable public-key cryptography:
- **`cmd/cmd.go:2299`**: Ed25519 key generation for the SSH identity key.
- **`cmd/cmd.go:2304`**: serializes that Ed25519 private key with `ssh.MarshalPrivateKey`.
- **`cmd/cmd.go:2317`**: wraps the Ed25519 public key as an SSH public key.
- **`auth/auth.go:34` and `auth/auth.go:66`**: parse the SSH private key. The key is Ed25519 in the code I saw, but the call doesn't fix the type.
- **`auth/auth.go:78`**: signs data with that SSH private key, which is Ed25519 signing in practice.
- **`server/model_recommendations_test.go:628`**: Ed25519 key generation in a test.
- **`server/model_recommendations_test.go:632`**: serializes that key in a test.
- **`server/model_recommendations_test.go:664`**: verifies an SSH signature in a test.
- **`app/updater/updater_windows.go:324`**: parses an X.509 certificate. The certificate's key algorithm isn't fixed by the call, so I recorded it as unknown.
- **`transfer/redirect_test.go:603-606`**: builds a TLS client config in a test. The key exchange and signatures depend on the TLS negotiation, so I recorded the algorithm as unknown.

I left out the SHA-256 and MD5 hashes and the random-number generation. A quantum computer doesn't break them in the same way.

```json
{"claims": [
{"component":"","file":"cmd/cmd.go","lines":[2299,2299],"algorithm":"Ed25519","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"cmd/cmd.go","lines":[2304,2304],"algorithm":"Ed25519","what":"key","verdict":"vulnerable"},
{"component":"","file":"cmd/cmd.go","lines":[2317,2317],"algorithm":"Ed25519","what":"key","verdict":"vulnerable"},
{"component":"","file":"auth/auth.go","lines":[34,34],"algorithm":"Ed25519","what":"key","verdict":"vulnerable"},
{"component":"","file":"auth/auth.go","lines":[66,66],"algorithm":"Ed25519","what":"key","verdict":"vulnerable"},
{"component":"","file":"auth/auth.go","lines":[78,78],"algorithm":"Ed25519","what":"signature","verdict":"vulnerable"},
{"component":"","file":"server/model_recommendations_test.go","lines":[628,628],"algorithm":"Ed25519","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"server/model_recommendations_test.go","lines":[632,632],"algorithm":"Ed25519","what":"key","verdict":"vulnerable"},
{"component":"","file":"server/model_recommendations_test.go","lines":[664,664],"algorithm":"Ed25519","what":"signature","verdict":"vulnerable"},
{"component":"","file":"app/updater/updater_windows.go","lines":[324,324],"algorithm":"unknown","what":"certificate","verdict":"vulnerable"},
{"component":"","file":"transfer/redirect_test.go","lines":[606,606],"algorithm":"unknown","what":"protocol","verdict":"vulnerable"}
]}
```