**The repository is not ready for post-quantum cryptography.** Every public-key use I found relies on Ed25519 or on X.509/TLS, and a quantum computer breaks both. I found no post-quantum algorithms. The key type is Ed25519, which `auth/auth.go` reads from an SSH key file. The calls below are the ones I saw. Calls to `auth.Sign` in other files go through `auth/auth.go:78`, so I didn't list them again.

- `auth/auth.go:34` and `:66` parse an SSH private key. `:39` and `:72` serialize its public key.
- `auth/auth.go:78` signs data with that private key.
- `cmd/cmd.go:2299` generates an Ed25519 key pair.
- `cmd/cmd.go:2304` serializes the private key, and `:2317` and `:2322` build and serialize the public key.
- `app/updater/updater_windows.go:324` parses an X.509 certificate. I didn't see which key algorithm it uses.
- Test code:
  - `server/model_recommendations_test.go:628` generates an Ed25519 key.
  - `:632` serializes the private key, `:655` parses the public key, and `:664` verifies a signature.
  - `transfer/redirect_test.go:603-606` builds a certificate pool and a TLS client config.

```json
{"claims": [
{"component":"","file":"auth/auth.go","lines":[34,34],"algorithm":"Ed25519","what":"key","verdict":""},
{"component":"","file":"auth/auth.go","lines":[39,39],"algorithm":"Ed25519","what":"key","verdict":""},
{"component":"","file":"auth/auth.go","lines":[66,66],"algorithm":"Ed25519","what":"key","verdict":""},
{"component":"","file":"auth/auth.go","lines":[72,72],"algorithm":"Ed25519","what":"key","verdict":""},
{"component":"","file":"auth/auth.go","lines":[78,78],"algorithm":"Ed25519","what":"signature","verdict":""},
{"component":"","file":"cmd/cmd.go","lines":[2299,2299],"algorithm":"Ed25519","what":"key-generation","verdict":""},
{"component":"","file":"cmd/cmd.go","lines":[2304,2304],"algorithm":"Ed25519","what":"key","verdict":""},
{"component":"","file":"cmd/cmd.go","lines":[2317,2317],"algorithm":"Ed25519","what":"key","verdict":""},
{"component":"","file":"cmd/cmd.go","lines":[2322,2322],"algorithm":"Ed25519","what":"key","verdict":""},
{"component":"","file":"app/updater/updater_windows.go","lines":[324,324],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"server/model_recommendations_test.go","lines":[628,628],"algorithm":"Ed25519","what":"key-generation","verdict":""},
{"component":"","file":"server/model_recommendations_test.go","lines":[632,632],"algorithm":"Ed25519","what":"key","verdict":""},
{"component":"","file":"server/model_recommendations_test.go","lines":[655,655],"algorithm":"unknown","what":"key","verdict":""},
{"component":"","file":"server/model_recommendations_test.go","lines":[664,664],"algorithm":"unknown","what":"signature","verdict":""},
{"component":"","file":"transfer/redirect_test.go","lines":[603,604],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"transfer/redirect_test.go","lines":[606,606],"algorithm":"unknown","what":"protocol","verdict":""}
]}
```