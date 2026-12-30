**No, the repository is not ready for post-quantum cryptography.** The Go code uses RSA, ECDSA P-256 and TLS 1.2 ECDHE key exchange. A quantum computer breaks all of these, and I found no post-quantum algorithm anywhere in it.

This comes from the scanner inventory only. I did not open the source files to check the lines myself. The inventory's non-Go findings (`.mjs`, `.ts`, `.py`) are out of scope, so I left them out.

**Production code that runs (reachable from `runServe`):**
- `proxy/internal/identity/oidc.go:178` parses an ECDSA P-256 public key from an OIDC JWK.
- `proxy/internal/identity/tls.go:63` loads the server's X.509 key pair with `tls.LoadX509KeyPair`.
- `proxy/internal/identity/tls.go:71-73` sets ECDHE-ECDSA and ECDHE-RSA cipher suites. This is the TLS 1.2 server configuration, and its ECDHE key exchange and ECDSA/RSA authentication are quantum-vulnerable. I listed these as one claim per line.
- `proxy/internal/identity/tls.go:113` parses the client CA certificate.
- `shared/platform/cabundle/cabundle.go:67` parses CA bundle certificates.
- `shared/platform/postgresconfig/postgresconfig.go:67` adds CA certificates to a root pool, which is trust for the Postgres connection.
- `proxy/cmd/caveman-proxy/main.go:370` wraps the listener with `tls.NewListener`.
- `proxy/internal/standalone/standalone.go:588` sets up the client TLS config.

**Production verification code the scanner marks unreachable:**
- `proxy/internal/identity/oidc.go:249` verifies JWTs with RSA PKCS#1 v1.5 and SHA-256.
- `proxy/internal/identity/oidc.go:252` verifies JWTs with ECDSA.

The unreachable flag looks doubtful, since the ECDSA key parsing at line 178 is reachable. Treat these two as live.

**Test code (all marked unreachable):**
- RSA key generation in `oidc_test.go` at lines 102, 144, 146, 214, 215, 259 (1024-bit), 260, 293 and 345.
- RSA signing in `oidc_test.go` at line 71 and ECDSA signing at line 73.
- ECDSA P-256 key generation in `oidc_test.go` at lines 103 and 145, in `config_test.go:715`, in `tls_test.go` at lines 39, 53 and 329, in `principal_sources_test.go` at lines 46, 52 and 71, and in `cabundle_test.go:19`.
- ECDSA signing in `principal_sources_test.go:81`.
- EC private-key marshalling in `tls_test.go:60` and `principal_sources_test.go:59`.
- Test certificate creation (`x509.CreateCertificate`) in `config_test.go:720`, `tls_test.go` at lines 42, 56 and 332, `principal_sources_test.go` at lines 49 and 53, and `cabundle_test.go:24`.

I did not list test-only certificate parsing and TLS test servers separately, because they add nothing beyond the entries above.

**Migration:** the priorities are the TLS server and client configuration, which needs a hybrid post-quantum key exchange once your Go version supports it, and the OIDC verification, which depends on the identity provider's signature algorithms.

```json
{"claims": [
{"component":"","file":"proxy/internal/identity/oidc.go","lines":[178,178],"algorithm":"ECDSA","what":"key","verdict":""},
{"component":"","file":"proxy/internal/identity/oidc.go","lines":[249,249],"algorithm":"RSA","what":"signature","verdict":""},
{"component":"","file":"proxy/internal/identity/oidc.go","lines":[252,252],"algorithm":"ECDSA","what":"signature","verdict":""},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[63,63],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[71,71],"algorithm":"ECDH","what":"protocol","verdict":""},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[72,72],"algorithm":"ECDH","what":"protocol","verdict":""},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[73,73],"algorithm":"ECDH","what":"protocol","verdict":""},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[113,113],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"proxy/cmd/caveman-proxy/main.go","lines":[370,370],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"proxy/internal/standalone/standalone.go","lines":[588,588],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"shared/platform/cabundle/cabundle.go","lines":[67,67],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"shared/platform/postgresconfig/postgresconfig.go","lines":[67,67],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[71,71],"algorithm":"RSA","what":"signature","verdict":""},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[73,73],"algorithm":"ECDSA","what":"signature","verdict":""},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[102,102],"algorithm":"RSA","what":"key-generation","verdict":""},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[103,103],"algorithm":"ECDSA","what":"key-generation","verdict":""},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[144,144],"algorithm":"RSA","what":"key-generation","verdict":""},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[145,145],"algorithm":"ECDSA","what":"key-generation","verdict":""},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[146,146],"algorithm":"RSA","what":"key-generation","verdict":""},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[214,214],"algorithm":"RSA","what":"key-generation","verdict":""},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[215,215],"algorithm":"RSA","what":"key-generation","verdict":""},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[259,259],"algorithm":"RSA","what":"key-generation","verdict":""},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[260,260],"algorithm":"RSA","what":"key-generation","verdict":""},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[293,293],"algorithm":"RSA","what":"key-generation","verdict":""},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[345,345],"algorithm":"RSA","what":"key-generation","verdict":""},
{"component":"","file":"proxy/internal/config/config_test.go","lines":[715,715],"algorithm":"ECDSA","what":"key-generation","verdict":""},
{"component":"","file":"proxy/internal/config/config_test.go","lines":[720,720],"algorithm":"ECDSA","what":"certificate","verdict":""},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[39,39],"algorithm":"ECDSA","what":"key-generation","verdict":""},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[42,42],"algorithm":"ECDSA","what":"certificate","verdict":""},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[53,53],"algorithm":"ECDSA","what":"key-generation","verdict":""},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[56,56],"algorithm":"ECDSA","what":"certificate","verdict":""},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[60,60],"algorithm":"ECDSA","what":"key","verdict":""},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[329,329],"algorithm":"ECDSA","what":"key-generation","verdict":""},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[332,332],"algorithm":"ECDSA","what":"certificate","verdict":""},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[46,46],"algorithm":"ECDSA","what":"key-generation","verdict":""},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[49,49],"algorithm":"ECDSA","what":"certificate","verdict":""},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[52,52],"algorithm":"ECDSA","what":"key-generation","verdict":""},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[53,54],"algorithm":"ECDSA","what":"certificate","verdict":""},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[59,59],"algorithm":"ECDSA","what":"key","verdict":""},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[71,71],"algorithm":"ECDSA","what":"key-generation","verdict":""},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[81,81],"algorithm":"ECDSA","what":"signature","verdict":""},
{"component":"","file":"shared/platform/cabundle/cabundle_test.go","lines":[19,19],"algorithm":"ECDSA","what":"key-generation","verdict":""},
{"component":"","file":"shared/platform/cabundle/cabundle_test.go","lines":[24,24],"algorithm":"ECDSA","what":"certificate","verdict":""}
]}
```