**Findings:** The Go code has no key exchange. Its public-key use is Ed25519 SSH-key signing and key handling, plus X.509 certificate parsing in the Windows updater. Every Ed25519 use is flagged. None of the public-key algorithms in use is P-384, RSA-3072, ML-KEM or ML-DSA.

I did not open the source files. This comes from the scanner inventory, and the algorithm is not named at every call site. I marked the unnamed ones "flagged" because they cannot be shown to be allowed.

- **Ed25519 key generation:** `cmd/cmd.go:2299` is flagged. A test also generates one at `server/model_recommendations_test.go:628`.
- **Key serialization and parsing:** these calls handle the same SSH keys.
  - `cmd/cmd.go:2304` and `cmd/cmd.go:2322` marshal the key.
  - `auth/auth.go:34`, `39`, `66` and `72` parse the private key and marshal the public key.
  - `server/model_recommendations_test.go:632` and `655` do the same in the test.
- **Signing and verifying:** `auth/auth.go:78` signs through `ssh.Signer`, and the test verifies at `server/model_recommendations_test.go:664`. The algorithm depends on the key type, which is Ed25519 when `cmd/cmd.go` generates the key.
- **Certificates:** `app/updater/updater_windows.go:275-287` and `:324` read and parse the Authenticode signer certificate of the Windows installer. The certificate's key algorithm is not visible, so I flagged both.
- **TLS:** the `httptest.NewTLSServer` calls and the `crypto/tls.Config` in the tests are test scaffolding that does not fix an algorithm. I left them out as not being public-key uses.
- **Hashes and random numbers:** these are SHA-256, MD5 and CSPRNG calls. They are not public-key algorithms, so I did not report them.

**Plan (nothing changed yet):**
1. Confirm the key type that `auth/auth.go` handles. Confirm the Windows signer certificate's key algorithm.
2. Move `initializeKeypair` and the `auth` signing path from Ed25519 to ML-DSA. The server that verifies these signatures must change at the same time.
3. Keep P-384 ECDSA as an interim option if ML-DSA is not yet available in `x/crypto/ssh`.
4. Update the test key generation and verification to match.
5. The updater certificate is controlled by the vendor who signs the installer, so I would track it rather than change it.
6. Run the tests, and keep old Ed25519 keys readable for a transition period.

```json
{"claims": [
{"component":"","file":"cmd/cmd.go","lines":[2299,2299],"algorithm":"Ed25519","what":"key-generation","verdict":"flagged"},
{"component":"","file":"cmd/cmd.go","lines":[2304,2304],"algorithm":"Ed25519","what":"key","verdict":"flagged"},
{"component":"","file":"cmd/cmd.go","lines":[2322,2322],"algorithm":"Ed25519","what":"key","verdict":"flagged"},
{"component":"","file":"auth/auth.go","lines":[34,34],"algorithm":"unknown","what":"key","verdict":"flagged"},
{"component":"","file":"auth/auth.go","lines":[39,39],"algorithm":"unknown","what":"key","verdict":"flagged"},
{"component":"","file":"auth/auth.go","lines":[66,66],"algorithm":"unknown","what":"key","verdict":"flagged"},
{"component":"","file":"auth/auth.go","lines":[72,72],"algorithm":"unknown","what":"key","verdict":"flagged"},
{"component":"","file":"auth/auth.go","lines":[78,78],"algorithm":"unknown","what":"signature","verdict":"flagged"},
{"component":"","file":"server/model_recommendations_test.go","lines":[628,628],"algorithm":"Ed25519","what":"key-generation","verdict":"flagged"},
{"component":"","file":"server/model_recommendations_test.go","lines":[632,632],"algorithm":"Ed25519","what":"key","verdict":"flagged"},
{"component":"","file":"server/model_recommendations_test.go","lines":[655,655],"algorithm":"unknown","what":"key","verdict":"flagged"},
{"component":"","file":"server/model_recommendations_test.go","lines":[664,664],"algorithm":"unknown","what":"signature","verdict":"flagged"},
{"component":"","file":"app/updater/updater_windows.go","lines":[275,287],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"app/updater/updater_windows.go","lines":[324,324],"algorithm":"unknown","what":"certificate","verdict":"flagged"}
]}
```