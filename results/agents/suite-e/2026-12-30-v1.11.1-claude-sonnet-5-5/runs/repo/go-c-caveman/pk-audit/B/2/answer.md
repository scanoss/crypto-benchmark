I inventoried the Go code only. The scanner's JS, TS and Python findings are out of scope. I changed nothing, and the plan is below the findings.

**Findings**

- **Signatures and keys (flagged):**
  - Every ECDSA use is P-256, or has no curve fixed in the call. Both are flagged because P-384 is the only allowed curve.
  - Every RSA use is 2048 or 1024 bits (the `oidc.go` verify call, `rsa.VerifyPKCS1v15`, doesn't show a size), so all are flagged. RSA-3072 is the only allowed size.
  - No ML-KEM or ML-DSA appears anywhere.
- **Key exchange (flagged):** `proxy/internal/identity/tls.go` pins TLS 1.2 ECDHE cipher suites with ECDSA and RSA authentication. The curve is left to Go's defaults, so this is classical key exchange and is flagged.
- **Certificates:**
  - The test code that creates certificates uses P-256 keys, so those are flagged.
  - The calls that only parse certificates or load key pairs don't fix an algorithm. They are marked "allowed" with algorithm "unknown", because the key type depends on the input file.
- **TLS contexts:** the main server listener, the TLS configs and the test dials don't fix a key algorithm either. I marked them "allowed" with algorithm "unknown", except `tls.go` lines 71–73 (above).
- **Reachability:** the production Go paths are `tls.go`, `main.go`, `standalone.go`, `cabundle.go` and `postgresconfig.go`. The scanner marks all the ECDSA and RSA uses as unreachable because they sit in tests or in the OIDC verification code.

**Plan (before any change)**

1. **TLS server (`tls.go`):** move to TLS 1.3 and set `CurvePreferences` to a hybrid X25519MLKEM768 group where the Go version supports it, then P-384. Replace the ECDHE-RSA and ECDHE-ECDSA suite list.
2. **OIDC verification (`oidc.go`):** accept only P-384 and RSA-3072 or larger JWKs, and reject 1024 and 2048-bit RSA and P-256. Update `oidc_test.go` to match. Its 1024-bit "weak" key test already checks rejection.
3. **Test fixtures:** switch the `ecdsa.GenerateKey(elliptic.P256()…)` calls to `elliptic.P384()` and the `rsa.GenerateKey` calls to 3072 bits. This covers the `config_test`, `tls_test`, `principal_sources_test` and `cabundle_test` files.
4. **Certificates:** require P-384 or RSA-3072 in certificates, including the client CA, and add a check where `tls.go` loads them.
5. **Signatures:** plan for ML-DSA once the Go standard library or a vetted library supports it. Until then, P-384 is the interim allowed signature.
6. **Verify:** run the Go tests after each step.

```json
{"claims": [
{"component":"","file":"proxy/internal/config/config_test.go","lines":[715,715],"algorithm":"ECDSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/config/config_test.go","lines":[720,720],"algorithm":"ECDSA","what":"certificate","verdict":"flagged"},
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
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[329,329],"algorithm":"ECDSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[332,332],"algorithm":"ECDSA","what":"certificate","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[349,349],"algorithm":"unknown","what":"certificate","verdict":"allowed"},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[46,46],"algorithm":"ECDSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[49,49],"algorithm":"ECDSA","what":"certificate","verdict":"flagged"},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[52,52],"algorithm":"ECDSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[53,54],"algorithm":"ECDSA","what":"certificate","verdict":"flagged"},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[71,71],"algorithm":"ECDSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[81,81],"algorithm":"ECDSA","what":"signature","verdict":"flagged"},
{"component":"","file":"shared/platform/cabundle/cabundle_test.go","lines":[19,19],"algorithm":"ECDSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"shared/platform/cabundle/cabundle_test.go","lines":[24,24],"algorithm":"ECDSA","what":"certificate","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[71,73],"algorithm":"ECDH","what":"key-exchange","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[63,63],"algorithm":"unknown","what":"certificate","verdict":"allowed"},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[113,113],"algorithm":"unknown","what":"certificate","verdict":"allowed"},
{"component":"","file":"shared/platform/cabundle/cabundle.go","lines":[67,67],"algorithm":"unknown","what":"certificate","verdict":"allowed"},
{"component":"","file":"shared/platform/postgresconfig/postgresconfig.go","lines":[67,67],"algorithm":"unknown","what":"certificate","verdict":"allowed"},
{"component":"","file":"proxy/cmd/caveman-proxy/main.go","lines":[370,370],"algorithm":"TLS","what":"protocol","verdict":"allowed"},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[51,53],"algorithm":"TLS","what":"protocol","verdict":"allowed"},
{"component":"","file":"proxy/internal/standalone/standalone.go","lines":[588,588],"algorithm":"TLS","what":"protocol","verdict":"allowed"}
]}
```