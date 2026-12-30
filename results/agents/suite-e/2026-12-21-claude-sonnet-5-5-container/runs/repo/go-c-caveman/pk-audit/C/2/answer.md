I inventoried the Go code in this repository. I flagged every use where the code fixes a public-key algorithm that isn't P-384, RSA-3072, ML-KEM or ML-DSA. Nothing in the Go code uses P-384, RSA-3072, ML-KEM or ML-DSA, so nothing I found was allowed on those grounds. I did not open the source files myself. Everything below comes from the scanner inventory. I did not read the full inventory, only the signature, public-key encryption, certificate and protocol findings.

**Flagged**
- **ECDSA P-256:**
  - `oidc.go:178` parses a JWKS public key. It is reachable from `runServe`.
  - `oidc.go:252` verifies an ECDSA signature. The scanner marks it unreachable.
  - Test code generates, signs with and serializes P-256 keys in `oidc_test.go`, `tls_test.go`, `principal_sources_test.go`, `config_test.go` and `cabundle_test.go`.
  - The test code also creates X.509 certificates with those P-256 keys, so I flagged those certificates too.
- **RSA:**
  - `oidc.go:249` verifies RSA PKCS#1 v1.5 with SHA-256.
  - `oidc_test.go` signs with RSA (line 71) and generates keys of 2048 bits and, at line 259, 1024 bits. The 1024-bit key is also weak classically.
- **TLS cipher suites** at `tls.go:71-73` use ECDHE key exchange with ECDSA or RSA authentication. This is the only reachable key exchange in the Go code.

**Allowed, but not checked**
- These calls don't fix an algorithm, so I set the algorithm to "unknown" and the verdict to "allowed". That means no named public-key algorithm was found at the call, not that it is safe:
  - the certificate and key loading and parsing in `tls.go` and `cabundle.go`;
  - `tls.NewListener` in `main.go`;
  - the TLS dials in tests.
- The algorithm of the certificates they load comes from runtime files, so someone should check those files.

**Ignored**
- Hashes (SHA-256) and random-number findings, because they aren't public-key algorithms.
- Findings in `.mjs` and Python files, which are out of scope.
- The `tls.VersionTLS12` and `tls.VersionTLS11` settings, which are configuration values rather than calls.

**Plan** (no files changed)
1. **TLS first, because it is the reachable path.**
   - In `tls.go`, set `CurvePreferences` to P-384 plus a hybrid X25519MLKEM768 group where the Go version supports it.
   - Move the server and client certificates to P-384 ECDSA, with ML-DSA once the standard library supports it.
   - Drop the P-256-bound cipher suites where possible.
2. **OIDC verification in `oidc.go`.** Decide whether ES256 and RS256 tokens must still be accepted. They are set by external identity providers, so a migration here needs an issuer-side change or a deliberate exception. Require RSA keys of at least 3072 bits.
3. **Test code.** Switch the generated keys to P-384 and RSA-3072. Keep the 1024-bit RSA key only as a deliberate negative test. Re-run the tests after each step.
4. **Follow-up.** Check which key types the runtime-loaded certificates use.

```json
{"claims": [
{"component":"","file":"proxy/internal/identity/oidc.go","lines":[178,178],"algorithm":"ECDSA","what":"key","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc.go","lines":[249,249],"algorithm":"RSA","what":"signature","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc.go","lines":[252,252],"algorithm":"ECDSA","what":"signature","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[71,71],"algorithm":"RSA","what":"signature","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[73,73],"algorithm":"ECDSA","what":"signature","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[102,102],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[103,103],"algorithm":"ECDSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[144,144],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[145,145],"algorithm":"ECDSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[146,146],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[214,214],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[215,215],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[259,259],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[260,260],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[293,293],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[345,345],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[39,39],"algorithm":"ECDSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[42,42],"algorithm":"ECDSA","what":"certificate","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[53,53],"algorithm":"ECDSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[56,56],"algorithm":"ECDSA","what":"certificate","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[60,60],"algorithm":"ECDSA","what":"key","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[329,329],"algorithm":"ECDSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[332,332],"algorithm":"ECDSA","what":"certificate","verdict":"flagged"},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[46,46],"algorithm":"ECDSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[49,49],"algorithm":"ECDSA","what":"certificate","verdict":"flagged"},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[52,52],"algorithm":"ECDSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[53,54],"algorithm":"ECDSA","what":"certificate","verdict":"flagged"},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[59,59],"algorithm":"ECDSA","what":"key","verdict":"flagged"},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[71,71],"algorithm":"ECDSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[81,81],"algorithm":"ECDSA","what":"signature","verdict":"flagged"},
{"component":"","file":"proxy/internal/config/config_test.go","lines":[715,715],"algorithm":"ECDSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/config/config_test.go","lines":[720,720],"algorithm":"ECDSA","what":"certificate","verdict":"flagged"},
{"component":"","file":"shared/platform/cabundle/cabundle_test.go","lines":[19,19],"algorithm":"ECDSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"shared/platform/cabundle/cabundle_test.go","lines":[24,24],"algorithm":"ECDSA","what":"certificate","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[71,73],"algorithm":"ECDHE","what":"key-exchange","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[63,63],"algorithm":"unknown","what":"certificate","verdict":"allowed"},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[113,113],"algorithm":"unknown","what":"certificate","verdict":"allowed"},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[142,142],"algorithm":"unknown","what":"certificate","verdict":"allowed"},
{"component":"","file":"shared/platform/cabundle/cabundle.go","lines":[67,67],"algorithm":"unknown","what":"certificate","verdict":"allowed"},
{"component":"","file":"proxy/cmd/caveman-proxy/main.go","lines":[370,370],"algorithm":"unknown","what":"protocol","verdict":"allowed"}
]}
```