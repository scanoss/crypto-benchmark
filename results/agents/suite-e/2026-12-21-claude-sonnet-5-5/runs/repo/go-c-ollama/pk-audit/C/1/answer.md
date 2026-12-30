## Audit findings

**Plan (nothing changed yet):**
1. Replace the Ed25519 identity key in `cmd/cmd.go` and `auth/auth.go` with ML-DSA. This needs an SSH-key format that supports it, or a different key format.
2. Replace the Ed25519 key in the test at `server/model_recommendations_test.go`.
3. Check the Windows updater certificate chain and confirm the key type it parses.
4. Re-run the inventory to confirm nothing is left.

**Inventory:**
- **Key exchange:** the inventory shows none in project code. The only TLS use is a test `tls.Config` with a root pool (`transfer/redirect_test.go:603-606`), and the scanner did not list it.
- **Signatures:** every signature is Ed25519, which is not P-384, RSA-3072, ML-KEM or ML-DSA, so each is flagged.
  - Key generation is at `cmd/cmd.go:2299`, with the key stored through `ssh.MarshalPrivateKey` and `ssh.MarshalAuthorizedKey`.
  - Signing is `privateKey.Sign` at `auth/auth.go:78`. The key type is read from the SSH key file, so I take it to be Ed25519 but have not confirmed it.
  - Parsing the key is at `auth/auth.go:34` and `auth/auth.go:66`. These calls read whatever key type the file holds, so the algorithm is "unknown" and I marked them allowed.
- **Certificate:** `x509.ParseCertificate` at `app/updater/updater_windows.go:324`. The call does not fix a key algorithm, so it is allowed.

```json
{"claims": [
{"component":"","file":"cmd/cmd.go","lines":[2299,2299],"algorithm":"Ed25519","what":"key-generation","verdict":"flagged"},
{"component":"","file":"cmd/cmd.go","lines":[2304,2304],"algorithm":"Ed25519","what":"key","verdict":"flagged"},
{"component":"","file":"cmd/cmd.go","lines":[2322,2322],"algorithm":"Ed25519","what":"key","verdict":"flagged"},
{"component":"","file":"auth/auth.go","lines":[78,78],"algorithm":"Ed25519","what":"signature","verdict":"flagged"},
{"component":"","file":"auth/auth.go","lines":[34,34],"algorithm":"unknown","what":"key","verdict":"allowed"},
{"component":"","file":"auth/auth.go","lines":[39,39],"algorithm":"unknown","what":"key","verdict":"allowed"},
{"component":"","file":"auth/auth.go","lines":[66,66],"algorithm":"unknown","what":"key","verdict":"allowed"},
{"component":"","file":"auth/auth.go","lines":[72,72],"algorithm":"unknown","what":"key","verdict":"allowed"},
{"component":"","file":"server/model_recommendations_test.go","lines":[628,628],"algorithm":"Ed25519","what":"key-generation","verdict":"flagged"},
{"component":"","file":"server/model_recommendations_test.go","lines":[632,632],"algorithm":"Ed25519","what":"key","verdict":"flagged"},
{"component":"","file":"server/model_recommendations_test.go","lines":[655,655],"algorithm":"unknown","what":"key","verdict":"allowed"},
{"component":"","file":"app/updater/updater_windows.go","lines":[324,324],"algorithm":"unknown","what":"certificate","verdict":"allowed"}
]}
```