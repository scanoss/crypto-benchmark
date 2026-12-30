I found no key exchange, signature or certificate use that is clearly P-384, RSA-3072, ML-KEM or ML-DSA. I made no changes. Every use I could pin to an algorithm is P-256 ECDSA or RSA-2048, RSA-1024 or an unspecified RSA size, so those are flagged. The call sites that don't name an algorithm are marked "allowed" by default; the TLS listener setup is the exception.

**Inventory**

- **Production code**
  - `proxy/internal/identity/oidc.go` verifies OIDC JWTs. It accepts RSA keys of any size (RS256, PKCS#1 v1.5) and P-256 ECDSA (ES256).
  - `proxy/internal/identity/tls.go` is the TLS server. It loads a certificate and key pair and sets TLS 1.2 or later. It allows ECDHE with ECDSA or RSA cipher suites, so the key exchange is ECDHE and the signatures are ECDSA or RSA. It also parses and verifies client CA certificates.
  - `shared/platform/cabundle/cabundle.go` parses CA certificates. `shared/platform/postgresconfig/postgresconfig.go` appends CA PEM certificates to a pool.
  - `proxy/cmd/caveman-proxy/main.go` wraps the listener in TLS.
- **Tests**
  - Tests generate P-256 ECDSA keys and certificates.
  - `proxy/internal/identity/oidc_test.go` also generates RSA-1024 and RSA-2048 keys and signs with them.
- **Hashes and HMAC**
  - SHA-256 and HMAC are used widely. They are not public-key algorithms, so I left them out of the claims.
- **Post-quantum**
  - I found no ML-KEM or ML-DSA use.

**Plan (nothing changed yet)**

1. **OIDC verification:** Raise the minimum RSA modulus to 3072 bits and decide whether to keep ES256. P-384 means ES384, which needs a new `elliptic.P384()` and SHA-384 branch.
2. **TLS server:**
   - Restrict `CurvePreferences` to P-384.
   - Drop the RSA and P-256 suites, or require TLS 1.3 with hybrid ML-KEM groups.
   - Require P-384 or RSA-3072 server and client certificates.
3. **Tests:** Switch the fixtures to P-384 and RSA-3072. Keep the RSA-1024 key only as a negative test.
4. **Verify:** Run `go test ./...`.

```json
{"claims": [
{"component":"","file":"proxy/internal/identity/oidc.go","lines":[171,171],"algorithm":"RSA","what":"key","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc.go","lines":[178,178],"algorithm":"ECDSA","what":"key","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc.go","lines":[249,249],"algorithm":"RSA","what":"signature","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc.go","lines":[252,252],"algorithm":"ECDSA","what":"signature","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[63,63],"algorithm":"unknown","what":"certificate","verdict":"allowed"},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[67,74],"algorithm":"ECDH","what":"protocol","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[113,113],"algorithm":"unknown","what":"certificate","verdict":"allowed"},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[142,142],"algorithm":"unknown","what":"certificate","verdict":"allowed"},
{"component":"","file":"proxy/cmd/caveman-proxy/main.go","lines":[370,370],"algorithm":"unknown","what":"protocol","verdict":"allowed"},
{"component":"","file":"shared/platform/cabundle/cabundle.go","lines":[67,67],"algorithm":"unknown","what":"certificate","verdict":"allowed"},
{"component":"","file":"shared/platform/postgresconfig/postgresconfig.go","lines":[67,67],"algorithm":"unknown","what":"certificate","verdict":"allowed"},
{"component":"","file":"proxy/internal/config/config_test.go","lines":[715,715],"algorithm":"ECDSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/config/config_test.go","lines":[720,720],"algorithm":"ECDSA","what":"certificate","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[71,71],"algorithm":"RSA","what":"signature","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[73,73],"algorithm":"ECDSA","what":"signature","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[102,102],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[103,103],"algorithm":"ECDSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[170,170],"algorithm":"RSA","what":"key","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[259,259],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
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
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[81,81],"algorithm":"ECDSA","what":"signature","verdict":"flagged"},
{"component":"","file":"shared/platform/cabundle/cabundle_test.go","lines":[19,19],"algorithm":"ECDSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"shared/platform/cabundle/cabundle_test.go","lines":[24,24],"algorithm":"ECDSA","what":"certificate","verdict":"flagged"}
]}
```