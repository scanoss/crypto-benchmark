**Findings.** I used only the scanner inventory and did not open the source files. It reports no key exchange: there are no ECDH, X25519, DH or ML-KEM calls. The only certificate use is one parse. The signature and key material in the inventory is all Ed25519 or SSH keys of unknown type.

**Flagged** (public-key algorithm outside P-384, RSA-3072, ML-KEM and ML-DSA):
- `cmd/cmd.go:2299` generates an Ed25519 keypair (`ed25519.GenerateKey`). It is reachable.
- `server/model_recommendations_test.go:628` generates an Ed25519 key in a test. It is unreachable.
- `cmd/cmd.go:2304` serializes the private key with `ssh.MarshalPrivateKey`. This is the Ed25519 key from line 2299, so I flagged it.
- `cmd/cmd.go:2322` serializes the public key with `ssh.MarshalAuthorizedKey`. This is the same Ed25519 key, so I flagged it.
- `server/model_recommendations_test.go:632` is `ssh.MarshalPrivateKey` on the test's Ed25519 key.

**Flagged because the algorithm is unknown.** The inventory doesn't say which key type these calls handle. In `auth/auth.go`, the SSH key is most likely Ed25519, given the `cmd.go` keygen, but I haven't confirmed it.
- `auth/auth.go:34` and `auth/auth.go:66` call `ssh.ParsePrivateKey`.
- `auth/auth.go:39` and `auth/auth.go:72` call `ssh.MarshalAuthorizedKey`.
- `server/model_recommendations_test.go:655` calls `ssh.ParsePublicKey`.

**Allowed:** `app/updater/updater_windows.go:324` calls `x509.ParseCertificate`. Parsing a certificate doesn't fix a key algorithm. It is unreachable. The algorithm of the certificate's key is unknown, so check it.

The scanner also found SHA-256 and MD5 hashes and CSPRNG calls. These aren't public-key algorithms, so I left them out.

**Plan** (nothing has been changed):
1. Confirm the key types behind `auth/auth.go` and the updater certificate by reading the source.
2. Replace Ed25519 in `cmd.initializeKeypair` and in `auth.Sign`/`auth.GetPublicKey` with ML-DSA. If SSH compatibility with the Ollama server is required, use a P-384 ECDSA key as an interim step.
3. Update the test key generation in `server/model_recommendations_test.go` to match.
4. Plan for migrating existing users' `id_ed25519` keys and for re-registering the public keys.
5. Add a test that fails when a disallowed key type is generated or parsed.

```json
{"claims": [
{"component":"","file":"cmd/cmd.go","lines":[2299,2299],"algorithm":"Ed25519","what":"key-generation","verdict":"flagged"},
{"component":"","file":"cmd/cmd.go","lines":[2304,2304],"algorithm":"Ed25519","what":"key","verdict":"flagged"},
{"component":"","file":"cmd/cmd.go","lines":[2322,2322],"algorithm":"Ed25519","what":"key","verdict":"flagged"},
{"component":"","file":"server/model_recommendations_test.go","lines":[628,628],"algorithm":"Ed25519","what":"key-generation","verdict":"flagged"},
{"component":"","file":"server/model_recommendations_test.go","lines":[632,632],"algorithm":"Ed25519","what":"key","verdict":"flagged"},
{"component":"","file":"server/model_recommendations_test.go","lines":[655,655],"algorithm":"unknown","what":"key","verdict":"flagged"},
{"component":"","file":"auth/auth.go","lines":[34,34],"algorithm":"unknown","what":"key","verdict":"flagged"},
{"component":"","file":"auth/auth.go","lines":[39,39],"algorithm":"unknown","what":"key","verdict":"flagged"},
{"component":"","file":"auth/auth.go","lines":[66,66],"algorithm":"unknown","what":"key","verdict":"flagged"},
{"component":"","file":"auth/auth.go","lines":[72,72],"algorithm":"unknown","what":"key","verdict":"flagged"},
{"component":"","file":"app/updater/updater_windows.go","lines":[324,324],"algorithm":"unknown","what":"certificate","verdict":"allowed"}
]}
```