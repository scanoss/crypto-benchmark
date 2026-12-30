No, the repository is not ready for post-quantum cryptography. Every public-key use I found relies on Ed25519 or X.509 certificates, and a quantum computer breaks both. I found no post-quantum algorithms (ML-KEM, ML-DSA or similar).

The quantum-vulnerable uses are:
- **Key generation:** `cmd/cmd.go:2299` generates an Ed25519 keypair.
- **Key serialization:** `cmd/cmd.go:2304` marshals the private key to SSH format. `cmd/cmd.go:2317` and `cmd/cmd.go:2322` create the SSH public key and marshal it for `authorized_keys`.
- **Key parsing:** `auth/auth.go:34` and `auth/auth.go:39` parse the private key and marshal its public key. `auth/auth.go:66` and `auth/auth.go:72` do the same in the signing function.
- **Signing:** `auth/auth.go:78` signs data with the Ed25519 SSH key. The callers `auth.Sign` in `api/client.go`, `server` and `app` all use this one call, so I report it once.
- **Certificate parsing:** `app/updater/updater_windows.go:324` parses an X.509 certificate. The certificate's public-key algorithm isn't fixed by the call, so I recorded it as unknown.
- **Tests:**
  - `server/model_recommendations_test.go:628` generates an Ed25519 key.
  - `server/model_recommendations_test.go:632` marshals that private key.
  - `server/model_recommendations_test.go:655` parses an SSH public key.
  - `server/model_recommendations_test.go:664` verifies an Ed25519 signature.
  - `transfer/redirect_test.go:606` builds a TLS client config.

I recorded the TLS config at `transfer/redirect_test.go:606` as a protocol use with unknown algorithm. I didn't list `x509.NewCertPool` at line 603, because it builds a trust pool and performs no cryptographic operation.

The algorithm for the keys parsed in `auth/auth.go` isn't fixed by the call. The code generates Ed25519 keys (`cmd/cmd.go:2299`) and uses the key file `id_ed25519`, so I recorded Ed25519.

```json
{"claims": [
{"component":"","file":"cmd/cmd.go","lines":[2299,2299],"algorithm":"Ed25519","what":"key-generation","verdict":""},
{"component":"","file":"cmd/cmd.go","lines":[2304,2304],"algorithm":"Ed25519","what":"key","verdict":""},
{"component":"","file":"cmd/cmd.go","lines":[2317,2317],"algorithm":"Ed25519","what":"key","verdict":""},
{"component":"","file":"cmd/cmd.go","lines":[2322,2322],"algorithm":"Ed25519","what":"key","verdict":""},
{"component":"","file":"auth/auth.go","lines":[34,34],"algorithm":"Ed25519","what":"key","verdict":""},
{"component":"","file":"auth/auth.go","lines":[39,39],"algorithm":"Ed25519","what":"key","verdict":""},
{"component":"","file":"auth/auth.go","lines":[66,66],"algorithm":"Ed25519","what":"key","verdict":""},
{"component":"","file":"auth/auth.go","lines":[72,72],"algorithm":"Ed25519","what":"key","verdict":""},
{"component":"","file":"auth/auth.go","lines":[78,78],"algorithm":"Ed25519","what":"signature","verdict":""},
{"component":"","file":"app/updater/updater_windows.go","lines":[324,324],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"server/model_recommendations_test.go","lines":[628,628],"algorithm":"Ed25519","what":"key-generation","verdict":""},
{"component":"","file":"server/model_recommendations_test.go","lines":[632,632],"algorithm":"Ed25519","what":"key","verdict":""},
{"component":"","file":"server/model_recommendations_test.go","lines":[655,655],"algorithm":"Ed25519","what":"key","verdict":""},
{"component":"","file":"server/model_recommendations_test.go","lines":[664,664],"algorithm":"Ed25519","what":"signature","verdict":""},
{"component":"","file":"transfer/redirect_test.go","lines":[606,606],"algorithm":"unknown","what":"protocol","verdict":""}
]}
```