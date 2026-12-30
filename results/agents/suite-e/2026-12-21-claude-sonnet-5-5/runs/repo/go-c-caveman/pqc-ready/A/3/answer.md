The repository is not post-quantum ready. Every public-key use I found is classical (RSA, ECDSA P-256, and TLS or X.509, which rely on those). A quantum computer breaks all of them. I found no post-quantum algorithms (ML-KEM, ML-DSA and similar).

I searched the Go sources with a pattern for the standard crypto APIs, then read the matching lines. I did not open the files themselves. `config.go` and `standalone.go` hold certificate-pool and TLS-config code that my search pattern did not match as a call, so I left them out. I did not run any hash or MAC checks, since those are outside the question.

**Production code**
- `proxy/internal/identity/oidc.go:171`: builds an RSA public key from a JWK (RS256).
- `proxy/internal/identity/oidc.go:178`: parses an ECDSA P-256 public key.
- `proxy/internal/identity/oidc.go:249`: RSA PKCS#1 v1.5 signature verification.
- `proxy/internal/identity/oidc.go:252`: ECDSA signature verification.
- `proxy/cmd/caveman-proxy/main.go:370`: TLS listener, which uses ECDHE/RSA/ECDSA handshakes.
- `proxy/internal/identity/tls.go:63`: loads an X.509 key pair.
- `proxy/internal/identity/tls.go:113`: parses a client CA certificate.
- `proxy/internal/identity/tls.go:142`: verifies a certificate chain.
- `shared/platform/cabundle/cabundle.go:67`: parses a CA certificate.
- `shared/platform/postgresconfig/postgresconfig.go:67`: loads CA roots for TLS.

**Test code**
- RSA and ECDSA key generation, signing and certificate creation in `oidc_test.go`, `tls_test.go`, `config_test.go`, `principal_sources_test.go` and `cabundle_test.go`.

```json
{"claims": [
{"component":"","file":"proxy/internal/identity/oidc.go","lines":[171,171],"algorithm":"RSA","what":"key","verdict":""},
{"component":"","file":"proxy/internal/identity/oidc.go","lines":[178,178],"algorithm":"ECDSA","what":"key","verdict":""},
{"component":"","file":"proxy/internal/identity/oidc.go","lines":[249,249],"algorithm":"RSA","what":"signature","verdict":""},
{"component":"","file":"proxy/internal/identity/oidc.go","lines":[252,252],"algorithm":"ECDSA","what":"signature","verdict":""},
{"component":"","file":"proxy/cmd/caveman-proxy/main.go","lines":[370,370],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[63,63],"algorithm":"unknown","what":"key","verdict":""},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[113,113],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[142,142],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"shared/platform/cabundle/cabundle.go","lines":[67,67],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"shared/platform/postgresconfig/postgresconfig.go","lines":[67,67],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"proxy/internal/config/config_test.go","lines":[715,715],"algorithm":"ECDSA","what":"key-generation","verdict":""},
{"component":"","file":"proxy/internal/config/config_test.go","lines":[720,720],"algorithm":"ECDSA","what":"certificate","verdict":""},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[71,71],"algorithm":"RSA","what":"signature","verdict":""},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[73,73],"algorithm":"ECDSA","what":"signature","verdict":""},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[102,103],"algorithm":"RSA","what":"key-generation","verdict":""},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[144,146],"algorithm":"RSA","what":"key-generation","verdict":""},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[170,170],"algorithm":"RSA","what":"key","verdict":""},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[214,215],"algorithm":"RSA","what":"key-generation","verdict":""},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[259,260],"algorithm":"RSA","what":"key-generation","verdict":""},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[293,293],"algorithm":"RSA","what":"key-generation","verdict":""},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[345,345],"algorithm":"RSA","what":"key-generation","verdict":""},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[39,39],"algorithm":"ECDSA","what":"key-generation","verdict":""},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[42,42],"algorithm":"ECDSA","what":"certificate","verdict":""},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[53,53],"algorithm":"ECDSA","what":"key-generation","verdict":""},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[56,56],"algorithm":"ECDSA","what":"certificate","verdict":""},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[99,99],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[171,171],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[184,184],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[329,329],"algorithm":"ECDSA","what":"key-generation","verdict":""},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[332,332],"algorithm":"ECDSA","what":"certificate","verdict":""},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[46,46],"algorithm":"ECDSA","what":"key-generation","verdict":""},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[49,49],"algorithm":"ECDSA","what":"certificate","verdict":""},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[52,53],"algorithm":"ECDSA","what":"certificate","verdict":""},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[71,71],"algorithm":"ECDSA","what":"key-generation","verdict":""},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[81,81],"algorithm":"ECDSA","what":"signature","verdict":""},
{"component":"","file":"shared/platform/cabundle/cabundle_test.go","lines":[19,19],"algorithm":"ECDSA","what":"key-generation","verdict":""},
{"component":"","file":"shared/platform/cabundle/cabundle_test.go","lines":[24,24],"algorithm":"ECDSA","what":"certificate","verdict":""}
]}
```