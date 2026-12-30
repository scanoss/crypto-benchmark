Findings, with a plan and no file changes:

**Inventory**
- **TLS server** (`proxy/internal/identity/tls.go`): it uses `tls.LoadX509KeyPair`. TLS 1.2 or later is allowed, with ECDHE key exchange and ECDSA or RSA certificates. No curve is pinned, so the Go defaults apply (X25519, P-256 and others). Flagged.
- **OIDC JWT verification** (`oidc.go`): RS256 verifies with `rsa.VerifyPKCS1v15`. The RSA key size isn't enforced where it's used, and the tests reject 1024-bit keys. ES256 verifies with ECDSA P-256. Both flagged.
- **Certificates:** `x509.ParseCertificate` runs on client CAs and bundles, and certificates are created in tests. Most keys are ECDSA P-256 (flagged). `x509.ParseCertificate` can't fix the algorithm, so those calls are "unknown", flagged.
- **Hashing, HMAC, AES and random numbers** are not public-key operations, so I left them out.

**Plan (no changes made yet)**
1. Pin TLS `CurvePreferences` to P-384 for now, then add the ML-KEM hybrid (X25519MLKEM768 in Go 1.24 and later) once a policy allows it.
2. Accept P-384 (ES384) and RSA of at least 3072 bits in OIDC, and reject smaller keys.
3. Move the test fixtures from P-256 and RSA-2048 to P-384 and RSA-3072.
4. Watch for ML-DSA support in the Go standard library or a library, and plan a migration for the signature and certificate paths.

```json
{"claims": [
{"component":"","file":"proxy/internal/identity/tls.go","lines":[63,63],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[67,75],"algorithm":"ECDH","what":"protocol","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[113,113],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc.go","lines":[171,171],"algorithm":"RSA","what":"key","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc.go","lines":[178,178],"algorithm":"ECDSA","what":"key","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc.go","lines":[249,249],"algorithm":"RSA","what":"signature","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc.go","lines":[252,252],"algorithm":"ECDSA","what":"signature","verdict":"flagged"},
{"component":"","file":"proxy/internal/config/config_test.go","lines":[715,715],"algorithm":"ECDSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/config/config_test.go","lines":[720,720],"algorithm":"ECDSA","what":"certificate","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[71,71],"algorithm":"RSA","what":"signature","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[73,73],"algorithm":"ECDSA","what":"signature","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[102,102],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[103,103],"algorithm":"ECDSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[259,259],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[39,39],"algorithm":"ECDSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[42,42],"algorithm":"ECDSA","what":"certificate","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[53,56],"algorithm":"ECDSA","what":"certificate","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[171,171],"algorithm":"unknown","what":"protocol","verdict":"flagged"},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[46,49],"algorithm":"ECDSA","what":"certificate","verdict":"flagged"},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[81,81],"algorithm":"ECDSA","what":"signature","verdict":"flagged"},
{"component":"","file":"shared/platform/cabundle/cabundle.go","lines":[67,67],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"shared/platform/cabundle/cabundle_test.go","lines":[19,24],"algorithm":"ECDSA","what":"certificate","verdict":"flagged"},
{"component":"","file":"shared/platform/postgresconfig/postgresconfig.go","lines":[66,67],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"proxy/internal/standalone/standalone.go","lines":[588,588],"algorithm":"unknown","what":"protocol","verdict":"flagged"}
]}
```