I found no key exchange, signature or certificate use that is P-384, RSA-3072, ML-KEM or ML-DSA. Every fixed public-key algorithm in the project is P-256 ECDSA or RSA, and I flagged all of them. I only grepped for crypto calls. I did not open every file, so the inventory could miss a use. I left out the many SHA-256 hash calls, because you asked about key exchange, signatures and certificates.

**Production code**
- **OIDC/JWT verification (`proxy/internal/identity/oidc.go`):**
  - It parses RSA JWKs (line 171) and verifies RS256 signatures with `rsa.VerifyPKCS1v15` (line 249). Both are flagged. The code doesn't fix the RSA key size.
  - It parses P-256 EC JWKs (line 178) and verifies ES256 signatures with `ecdsa.Verify` (line 252). Both are flagged.
- **TLS server (`proxy/internal/identity/tls.go`):**
  - It builds a `tls.Config` with a TLS 1.2 minimum (lines 51 and 67) and loads the key pair with `tls.LoadX509KeyPair` (line 63). The algorithm is set by the certificate files, so I recorded it as unknown and allowed.
  - It parses client CA certificates with `x509.ParseCertificate` (line 113). I recorded this as unknown and allowed.
- **Other TLS and certificate handling:**
  - The proxy's TLS listener is at `proxy/cmd/caveman-proxy/main.go` line 370.
  - The outbound TLS client config is at `proxy/internal/standalone/standalone.go` line 588.
  - The CA bundle parse is at `shared/platform/cabundle/cabundle.go` line 67.
  - I recorded all three as unknown and allowed.

**Test code**
- **P-256 ECDSA:**
  - Key generation and certificate creation are in `config_test.go` (715, 720), `identity/tls_test.go` (39, 42, 53, 56, 329, 332), `principal_sources_test.go` (46, 49, 52, 53, 71), and `cabundle_test.go` (19, 24).
  - ECDSA signing is in `oidc_test.go` (73) and `principal_sources_test.go` (81).
  - All are flagged.
- **RSA:** `oidc_test.go` generates RSA keys (2048-bit at lines 102, 144, 146, 214, 215, 260, 293 and 345; 1024-bit at line 259) and signs with them at line 71. All are flagged.

**Plan (nothing changed yet)**
1. Decide whether verifying external identity-provider tokens must keep RS256 and ES256 for compatibility. If it must, record an exception for `oidc.go`.
2. Move the TLS certificates the project issues or accepts to P-384 or RSA-3072. Then raise the TLS minimum to 1.3 and set curve preferences to include hybrid ML-KEM, which needs a newer Go release.
3. Switch the test fixtures to P-384 or RSA-3072. The 1024-bit and 2048-bit RSA tests in `oidc_test.go` check key-size rejection, so keep or adjust them on purpose.
4. Add a check that fails the build when a new non-allowed algorithm appears.

```json
{"claims": [
{"component":"","file":"proxy/internal/identity/oidc.go","lines":[171,171],"algorithm":"RSA","what":"key","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc.go","lines":[178,178],"algorithm":"ECDSA","what":"key","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc.go","lines":[249,249],"algorithm":"RSA","what":"signature","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc.go","lines":[252,252],"algorithm":"ECDSA","what":"signature","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[51,51],"algorithm":"unknown","what":"protocol","verdict":"allowed"},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[63,63],"algorithm":"unknown","what":"key","verdict":"allowed"},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[113,113],"algorithm":"unknown","what":"certificate","verdict":"allowed"},
{"component":"","file":"proxy/cmd/caveman-proxy/main.go","lines":[370,370],"algorithm":"unknown","what":"protocol","verdict":"allowed"},
{"component":"","file":"proxy/internal/standalone/standalone.go","lines":[588,588],"algorithm":"unknown","what":"protocol","verdict":"allowed"},
{"component":"","file":"shared/platform/cabundle/cabundle.go","lines":[67,67],"algorithm":"unknown","what":"certificate","verdict":"allowed"},
{"component":"","file":"proxy/internal/config/config_test.go","lines":[715,715],"algorithm":"ECDSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/config/config_test.go","lines":[720,720],"algorithm":"ECDSA","what":"certificate","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[39,39],"algorithm":"ECDSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[42,42],"algorithm":"ECDSA","what":"certificate","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[53,53],"algorithm":"ECDSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[56,56],"algorithm":"ECDSA","what":"certificate","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[329,329],"algorithm":"ECDSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[332,332],"algorithm":"ECDSA","what":"certificate","verdict":"flagged"},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[46,46],"algorithm":"ECDSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[49,49],"algorithm":"ECDSA","what":"certificate","verdict":"flagged"},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[52,52],"algorithm":"ECDSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[53,53],"algorithm":"ECDSA","what":"certificate","verdict":"flagged"},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[71,71],"algorithm":"ECDSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[81,81],"algorithm":"ECDSA","what":"signature","verdict":"flagged"},
{"component":"","file":"shared/platform/cabundle/cabundle_test.go","lines":[19,19],"algorithm":"ECDSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"shared/platform/cabundle/cabundle_test.go","lines":[24,24],"algorithm":"ECDSA","what":"certificate","verdict":"flagged"},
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
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[345,345],"algorithm":"RSA","what":"key-generation","verdict":"flagged"}
]}
```