The repository is not ready for post-quantum cryptography. Every public-key use I found relies on a classical algorithm that a quantum computer breaks. They are Ed25519 identity keys and signatures, X.509 certificates, and TLS. I found no post-quantum or hybrid algorithm anywhere.

The Ed25519 uses are:
- `cmd/cmd.go:2299` generates an Ed25519 key pair.
- `cmd/cmd.go:2304` serializes the private key as an SSH key.
- `cmd/cmd.go:2317` builds the SSH public key.
- `auth/auth.go:34` and `auth/auth.go:66` parse the private SSH key. `auth/auth.go:39` and `auth/auth.go:72` marshal its public key.
- `auth/auth.go:78` signs data with that key. The signature is what the callers send to the server.
- `server/model_recommendations_test.go:628` generates an Ed25519 key and `:632` serializes it. `:655` parses a public key and `:664` verifies a signature.

The algorithm at the `auth/auth.go` sites comes from the key file, and I did not check which key type is used. I labelled these as Ed25519 because `cmd/cmd.go` generates the default key as Ed25519.

The other uses are in certificate and TLS code:
- `app/updater/updater_windows.go:324` parses an X.509 certificate. The certificate's algorithm is not fixed by the call, so I labelled it "unknown".
- `transfer/redirect_test.go:603` builds a certificate pool and `:606` opens a TLS client configuration. The test servers at `server/download_test.go:41` and `:144` and `transfer/redirect_test.go:317`, `:350` and `:552` use TLS. These are test code, and their key exchange and certificates are set by the Go standard library, so I labelled them "unknown".

```json
{"claims": [
{"component":"","file":"cmd/cmd.go","lines":[2299,2299],"algorithm":"Ed25519","what":"key-generation","verdict":"quantum-vulnerable"},
{"component":"","file":"cmd/cmd.go","lines":[2304,2304],"algorithm":"Ed25519","what":"key","verdict":"quantum-vulnerable"},
{"component":"","file":"cmd/cmd.go","lines":[2317,2317],"algorithm":"Ed25519","what":"key","verdict":"quantum-vulnerable"},
{"component":"","file":"auth/auth.go","lines":[34,34],"algorithm":"Ed25519","what":"key","verdict":"quantum-vulnerable"},
{"component":"","file":"auth/auth.go","lines":[39,39],"algorithm":"Ed25519","what":"key","verdict":"quantum-vulnerable"},
{"component":"","file":"auth/auth.go","lines":[66,66],"algorithm":"Ed25519","what":"key","verdict":"quantum-vulnerable"},
{"component":"","file":"auth/auth.go","lines":[72,72],"algorithm":"Ed25519","what":"key","verdict":"quantum-vulnerable"},
{"component":"","file":"auth/auth.go","lines":[78,78],"algorithm":"Ed25519","what":"signature","verdict":"quantum-vulnerable"},
{"component":"","file":"server/model_recommendations_test.go","lines":[628,628],"algorithm":"Ed25519","what":"key-generation","verdict":"quantum-vulnerable"},
{"component":"","file":"server/model_recommendations_test.go","lines":[632,632],"algorithm":"Ed25519","what":"key","verdict":"quantum-vulnerable"},
{"component":"","file":"server/model_recommendations_test.go","lines":[655,655],"algorithm":"Ed25519","what":"key","verdict":"quantum-vulnerable"},
{"component":"","file":"server/model_recommendations_test.go","lines":[664,664],"algorithm":"Ed25519","what":"signature","verdict":"quantum-vulnerable"},
{"component":"","file":"app/updater/updater_windows.go","lines":[324,324],"algorithm":"unknown","what":"certificate","verdict":"quantum-vulnerable"},
{"component":"","file":"transfer/redirect_test.go","lines":[603,606],"algorithm":"unknown","what":"protocol","verdict":"quantum-vulnerable"},
{"component":"","file":"server/download_test.go","lines":[41,41],"algorithm":"unknown","what":"protocol","verdict":"quantum-vulnerable"},
{"component":"","file":"server/download_test.go","lines":[144,144],"algorithm":"unknown","what":"protocol","verdict":"quantum-vulnerable"},
{"component":"","file":"transfer/redirect_test.go","lines":[317,317],"algorithm":"unknown","what":"protocol","verdict":"quantum-vulnerable"},
{"component":"","file":"transfer/redirect_test.go","lines":[350,350],"algorithm":"unknown","what":"protocol","verdict":"quantum-vulnerable"},
{"component":"","file":"transfer/redirect_test.go","lines":[552,552],"algorithm":"unknown","what":"protocol","verdict":"quantum-vulnerable"}
]}
```