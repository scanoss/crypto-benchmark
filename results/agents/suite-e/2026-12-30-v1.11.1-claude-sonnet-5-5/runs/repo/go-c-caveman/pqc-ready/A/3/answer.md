**No, the repository is not ready for post-quantum cryptography.** Every public-key use I found is quantum-vulnerable: RSA, ECDSA over P-256, and TLS with ECDHE key exchange and X.509 certificates. I found no post-quantum algorithm anywhere in the Go source.

**Production code**
- `proxy/internal/identity/oidc.go`
  - Line 171 builds an RSA public key from a JWK.
  - Line 178 parses an ECDSA P-256 public key.
  - Line 249 verifies an RS256 signature with RSA PKCS#1 v1.5.
  - Line 252 verifies an ES256 signature with ECDSA.
- `proxy/internal/identity/tls.go`
  - Line 63 loads the server certificate and key.
  - Lines 67–73 configure TLS 1.2 or later with ECDHE key exchange and ECDSA or RSA suites.
  - Line 113 parses CA certificates.
  - Line 142 verifies a client certificate chain.
- `proxy/cmd/caveman-proxy/main.go:370` opens a TLS listener.
- `shared/platform/cabundle/cabundle.go:67` parses CA certificates.
- `shared/platform/postgresconfig/postgresconfig.go:67` loads CA roots for TLS. I did not open this file, so the algorithm is "unknown".
- `proxy/internal/standalone/standalone.go:588` configures the outbound TLS client. I did not open this file either.

**Test code**
- Test code generates RSA and ECDSA keys, signs, and creates certificates. The claims below include the ECDSA and RSA key generation and signing calls. They also include the certificate creation calls, the TLS dials and the TLS listener.
- I did not claim the certificate parse calls in the test files, the cert-pool and `X509KeyPair` calls, or the `leaf.Verify` call at `tls_test.go:349`.

**Not affected:** SHA-256, HMAC, AES, `crypto/rand` and `crypto/subtle` are symmetric or hash primitives. Quantum computers do not break them in the way they break RSA and elliptic curves, so I left them out.

```json
{"claims": [
{"component":"","file":"proxy/internal/identity/oidc.go","lines":[171,171],"algorithm":"RSA","what":"key","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/oidc.go","lines":[178,178],"algorithm":"ECDSA","what":"key","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/oidc.go","lines":[249,249],"algorithm":"RSA","what":"signature","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/oidc.go","lines":[252,252],"algorithm":"ECDSA","what":"signature","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[63,63],"algorithm":"unknown","what":"certificate","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[67,67],"algorithm":"ECDHE","what":"protocol","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[113,113],"algorithm":"unknown","what":"certificate","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[142,142],"algorithm":"unknown","what":"certificate","verdict":"vulnerable"},
{"component":"","file":"proxy/cmd/caveman-proxy/main.go","lines":[370,370],"algorithm":"ECDHE","what":"protocol","verdict":"vulnerable"},
{"component":"","file":"shared/platform/cabundle/cabundle.go","lines":[67,67],"algorithm":"unknown","what":"certificate","verdict":"vulnerable"},
{"component":"","file":"shared/platform/postgresconfig/postgresconfig.go","lines":[67,67],"algorithm":"unknown","what":"certificate","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/standalone/standalone.go","lines":[588,588],"algorithm":"unknown","what":"protocol","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/config/config_test.go","lines":[715,715],"algorithm":"ECDSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/config/config_test.go","lines":[720,720],"algorithm":"ECDSA","what":"certificate","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[71,71],"algorithm":"RSA","what":"signature","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[73,73],"algorithm":"ECDSA","what":"signature","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[102,102],"algorithm":"RSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[103,103],"algorithm":"ECDSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[144,144],"algorithm":"RSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[145,145],"algorithm":"ECDSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[146,146],"algorithm":"RSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[214,214],"algorithm":"RSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[215,215],"algorithm":"RSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[259,259],"algorithm":"RSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[260,260],"algorithm":"RSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[293,293],"algorithm":"RSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[345,345],"algorithm":"RSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[39,39],"algorithm":"ECDSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[42,42],"algorithm":"ECDSA","what":"certificate","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[53,53],"algorithm":"ECDSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[56,56],"algorithm":"ECDSA","what":"certificate","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[99,99],"algorithm":"ECDHE","what":"protocol","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[171,171],"algorithm":"ECDHE","what":"protocol","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[184,184],"algorithm":"ECDHE","what":"protocol","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[243,243],"algorithm":"ECDHE","what":"protocol","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[329,329],"algorithm":"ECDSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[332,332],"algorithm":"ECDSA","what":"certificate","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[46,46],"algorithm":"ECDSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[49,49],"algorithm":"ECDSA","what":"certificate","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[52,52],"algorithm":"ECDSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[53,53],"algorithm":"ECDSA","what":"certificate","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[71,71],"algorithm":"ECDSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[81,81],"algorithm":"ECDSA","what":"signature","verdict":"vulnerable"},
{"component":"","file":"shared/platform/cabundle/cabundle_test.go","lines":[19,19],"algorithm":"ECDSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"shared/platform/cabundle/cabundle_test.go","lines":[24,24],"algorithm":"ECDSA","what":"certificate","verdict":"vulnerable"}
]}
```