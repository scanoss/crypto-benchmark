The repository is not ready for post-quantum cryptography. I found 10 uses of quantum-vulnerable public-key cryptography, all classical (Ed25519 or X.509). I saw no post-quantum algorithms. These came from one pattern search over the `.go` files, plus a targeted look at `auth/` and at the `Sign(` call sites. I haven't read any of the files in full, so a use that didn't match the search could be missing.

- **Ed25519 key generation:** `cmd/cmd.go:2299` generates an Ed25519 key pair. `server/model_recommendations_test.go:628` does the same in a test.
- **SSH key handling:** `ssh.MarshalPrivateKey` and `ssh.NewPublicKey` serialize the Ed25519 keys. `ssh.ParsePrivateKey` reads the key from file. The calls are at `cmd/cmd.go:2304` and `cmd/cmd.go:2317`, and at `auth/auth.go:34` and `auth/auth.go:66`.
- **Signing:** `auth/auth.go:78` signs challenges with the SSH private key. The key type comes from the file, and the generated keys are Ed25519, so I labelled it Ed25519. Several other files call `auth.Sign` at that function's call sites, but those are wrappers and I didn't list them as separate uses.
- **Signature verification:** `server/model_recommendations_test.go:664` verifies an SSH signature.
- **X.509:** `app/updater/updater_windows.go:324` parses a certificate. I didn't see which key algorithm it uses, so I labelled it "unknown".

The `x509.NewCertPool` and `tls.Config` lines in `transfer/redirect_test.go` only set up a trust pool and a TLS config. They aren't key operations, so I left them out.

```json
{"claims": [
{"component":"","file":"cmd/cmd.go","lines":[2299,2299],"algorithm":"Ed25519","what":"key-generation","verdict":""},
{"component":"","file":"cmd/cmd.go","lines":[2304,2304],"algorithm":"Ed25519","what":"key","verdict":""},
{"component":"","file":"cmd/cmd.go","lines":[2317,2317],"algorithm":"Ed25519","what":"key","verdict":""},
{"component":"","file":"auth/auth.go","lines":[34,34],"algorithm":"Ed25519","what":"key","verdict":""},
{"component":"","file":"auth/auth.go","lines":[66,66],"algorithm":"Ed25519","what":"key","verdict":""},
{"component":"","file":"auth/auth.go","lines":[78,78],"algorithm":"Ed25519","what":"signature","verdict":""},
{"component":"","file":"server/model_recommendations_test.go","lines":[628,628],"algorithm":"Ed25519","what":"key-generation","verdict":""},
{"component":"","file":"server/model_recommendations_test.go","lines":[632,632],"algorithm":"Ed25519","what":"key","verdict":""},
{"component":"","file":"server/model_recommendations_test.go","lines":[664,664],"algorithm":"Ed25519","what":"signature","verdict":""},
{"component":"","file":"app/updater/updater_windows.go","lines":[324,324],"algorithm":"unknown","what":"certificate","verdict":""}
]}
```