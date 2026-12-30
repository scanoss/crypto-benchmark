No, the repository is not ready for post-quantum cryptography. It uses RSA, ECDSA and ECDHE (via TLS) and x509 certificates, all of which a quantum computer breaks. I found no post-quantum algorithms (no ML-KEM, ML-DSA or hybrid key exchange) in the Go source. The list follows.

I searched the Go source by pattern. I did not read every file in full, so a use that none of my patterns match could be missing.

**Production code**
- `proxy/internal/identity/oidc.go:171` builds an RSA public key from a JWK, used for RS256 JWT verification.
- `proxy/internal/identity/oidc.go:178` parses an ECDSA P-256 public key from a JWK.
- `proxy/internal/identity/oidc.go:249` verifies an RSA PKCS#1 v1.5 signature (RS256).
- `proxy/internal/identity/oidc.go:252` verifies an ECDSA P-256 signature (ES256).
- `proxy/internal/identity/tls.go:51` creates the server TLS config (TLS 1.2 or later) for the proxy listener.
- `proxy/internal/identity/tls.go:63` loads the server X.509 key pair.
- `proxy/internal/identity/tls.go:67-71` builds a TLS config with ECDHE-ECDSA and ECDHE-RSA cipher suites. These use elliptic-curve key exchange, and ECDSA or RSA authentication.
- `proxy/internal/identity/tls.go:113` parses client CA certificates.
- `proxy/internal/identity/tls.go:142` verifies the client certificate chain.
- `proxy/cmd/caveman-proxy/main.go:370` opens the TLS listener.
- `proxy/internal/standalone/standalone.go:588` opens the TLS client config for upstream connections.
- `shared/platform/cabundle/cabundle.go:67` parses CA certificates.
- `shared/platform/postgresconfig/postgresconfig.go:66-67` builds a CA pool for the Postgres TLS connection.

**Test code**
- `proxy/internal/config/config_test.go:715-720` generates an ECDSA P-256 key and creates a certificate.
- `proxy/internal/identity/oidc_test.go:71` signs with RSA PKCS#1 v1.5.
- `proxy/internal/identity/oidc_test.go:73` signs with ECDSA.
- `proxy/internal/identity/oidc_test.go:102-103`, `144-146`, `214-215`, `259-260`, `293`, `345` generate RSA and ECDSA keys.
- `proxy/internal/identity/oidc_test.go:170` serializes an RSA public key.
- `proxy/internal/identity/tls_test.go:39-46`, `53-60`, `329-336` generate ECDSA keys, create and parse certificates, and marshal the EC private key.
- `proxy/internal/identity/tls_test.go:108`, `246` load key pairs.
- `proxy/internal/identity/tls_test.go:171`, `184` open TLS client sessions.
- `proxy/internal/identity/tls_test.go:343`, `349` parse a certificate and verify it.
- `proxy/internal/standalone/principal_sources_test.go:46-59` generates ECDSA keys, creates and parses certificates, and marshals the EC private key.
- `proxy/internal/standalone/principal_sources_test.go:71` generates an ECDSA key.
- `proxy/internal/standalone/principal_sources_test.go:81` signs with ECDSA.
- `shared/platform/cabundle/cabundle_test.go:19-24` generates an ECDSA key and creates a certificate.
- `shared/platform/postgresconfig/postgresconfig_test.go:128`, `209` parse certificates.

```json
{"claims": [
{"component":"","file":"proxy/internal/identity/oidc.go","lines":[171,171],"algorithm":"RSA","what":"key","verdict":""},
{"component":"","file":"proxy/internal/identity/oidc.go","lines":[178,178],"algorithm":"ECDSA","what":"key","verdict":""},
{"component":"","file":"proxy/internal/identity/oidc.go","lines":[249,249],"algorithm":"RSA","what":"signature","verdict":""},
{"component":"","file":"proxy/internal/identity/oidc.go","lines":[252,252],"algorithm":"ECDSA","what":"signature","verdict":""},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[51,51],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[63,63],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[67,71],"algorithm":"ECDH","what":"protocol","verdict":""},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[113,113],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[142,142],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"proxy/cmd/caveman-proxy/main.go","lines":[370,370],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"proxy/internal/standalone/standalone.go","lines":[588,588],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"shared/platform/cabundle/cabundle.go","lines":[67,67],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"shared/platform/postgresconfig/postgresconfig.go","lines":[66,67],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"proxy/internal/config/config_test.go","lines":[715,715],"algorithm":"ECDSA","what":"key-generation","verdict":""},
{"component":"","file":"proxy/internal/config/config_test.go","lines":[720,720],"algorithm":"ECDSA","what":"certificate","verdict":""},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[71,71],"algorithm":"RSA","what":"signature","verdict":""},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[73,73],"algorithm":"ECDSA","what":"signature","verdict":""},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[102,102],"algorithm":"RSA","what":"key-generation","verdict":""},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[103,103],"algorithm":"ECDSA","what":"key-generation","verdict":""},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[144,144],"algorithm":"RSA","what":"key-generation","verdict":""},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[145,145],"algorithm":"ECDSA","what":"key-generation","verdict":""},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[146,146],"algorithm":"RSA","what":"key-generation","verdict":""},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[170,170],"algorithm":"RSA","what":"key","verdict":""},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[214,214],"algorithm":"RSA","what":"key-generation","verdict":""},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[215,215],"algorithm":"RSA","what":"key-generation","verdict":""},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[259,259],"algorithm":"RSA","what":"key-generation","verdict":""},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[260,260],"algorithm":"RSA","what":"key-generation","verdict":""},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[293,293],"algorithm":"RSA","what":"key-generation","verdict":""},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[345,345],"algorithm":"RSA","what":"key-generation","verdict":""},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[39,39],"algorithm":"ECDSA","what":"key-generation","verdict":""},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[42,42],"algorithm":"ECDSA","what":"certificate","verdict":""},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[46,46],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[53,53],"algorithm":"ECDSA","what":"key-generation","verdict":""},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[56,56],"algorithm":"ECDSA","what":"certificate","verdict":""},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[60,60],"algorithm":"ECDSA","what":"key","verdict":""},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[108,108],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[171,171],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[184,184],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[246,246],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[329,329],"algorithm":"ECDSA","what":"key-generation","verdict":""},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[332,332],"algorithm":"ECDSA","what":"certificate","verdict":""},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[336,336],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[343,343],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[349,349],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[46,46],"algorithm":"ECDSA","what":"key-generation","verdict":""},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[49,49],"algorithm":"ECDSA","what":"certificate","verdict":""},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[50,50],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[52,52],"algorithm":"ECDSA","what":"key-generation","verdict":""},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[59,59],"algorithm":"ECDSA","what":"key","verdict":""},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[71,71],"algorithm":"ECDSA","what":"key-generation","verdict":""},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[81,81],"algorithm":"ECDSA","what":"signature","verdict":""},
{"component":"","file":"shared/platform/cabundle/cabundle_test.go","lines":[19,19],"algorithm":"ECDSA","what":"key-generation","verdict":""},
{"component":"","file":"shared/platform/cabundle/cabundle_test.go","lines":[24,24],"algorithm":"ECDSA","what":"certificate","verdict":""},
{"component":"","file":"shared/platform/postgresconfig/postgresconfig_test.go","lines":[128,128],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"shared/platform/postgresconfig/postgresconfig_test.go","lines":[209,209],"algorithm":"unknown","what":"certificate","verdict":""}
]}
```