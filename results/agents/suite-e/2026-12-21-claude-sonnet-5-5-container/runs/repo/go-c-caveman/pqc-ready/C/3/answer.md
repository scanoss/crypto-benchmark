**No, the repository is not ready for post-quantum cryptography.** Every public-key use in the Go code is quantum-vulnerable: ECDSA, RSA, X.509 certificates, or TLS with ECDHE key exchange. I found no post-quantum algorithms, such as ML-KEM or ML-DSA.

This list comes from the scanner's inventory only. I did not open the source files myself.

**Production code (reachable from `caveman-proxy`):**
- `proxy/internal/identity/oidc.go:178` parses an ECDSA P-256 public key from an OIDC key set.
- `proxy/internal/identity/tls.go:63` loads the server's X.509 certificate and key. These are classical RSA or ECDSA keys.
- `proxy/internal/identity/tls.go:113` parses the client CA certificate.
- `shared/platform/cabundle/cabundle.go:67` parses the root CA certificates.
- `proxy/cmd/caveman-proxy/main.go:370` opens the TLS listener. `tls.go:51`, `tls.go:68` and `standalone.go:588` set the TLS configuration. Only ECDHE cipher suites with ECDSA or RSA authentication are allowed (`tls.go:71-73`). I did not list these configuration lines as claims, only the listener.

**Production code that the scanner marks unreachable (still present):**
- `oidc.go:249` verifies RSA PKCS#1 v1.5 signatures.
- `oidc.go:252` verifies ECDSA signatures.
- `tls.go:138` and `tls.go:142` verify X.509 certificates.

**Test code (all unreachable):**
- `proxy/internal/identity/oidc_test.go` generates and signs with RSA and ECDSA.
- `proxy/internal/identity/tls_test.go` generates ECDSA keys, marshals the key, and creates, parses and verifies certificates. It also opens TLS connections.
- `proxy/internal/standalone/principal_sources_test.go` does the same, plus an ECDSA signature at line 81.
- `proxy/internal/config/config_test.go` and `shared/platform/cabundle/cabundle_test.go` generate ECDSA keys and create certificates.
- `shared/platform/postgresconfig/postgresconfig_test.go` parses certificates.

The inventory also lists many Node/`.mjs` uses, such as Ed25519 and ECDSA P-256 signing and verification of release checksums. They are outside the Go-only scope, so I left them out of the claims.

```json
{"claims": [
{"component":"","file":"proxy/internal/identity/oidc.go","lines":[178,178],"algorithm":"ECDSA","what":"key","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/oidc.go","lines":[249,249],"algorithm":"RSA","what":"signature","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/oidc.go","lines":[252,252],"algorithm":"ECDSA","what":"signature","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[63,63],"algorithm":"unknown","what":"certificate","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[113,113],"algorithm":"unknown","what":"certificate","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[142,142],"algorithm":"unknown","what":"certificate","verdict":"vulnerable"},
{"component":"","file":"shared/platform/cabundle/cabundle.go","lines":[67,67],"algorithm":"unknown","what":"certificate","verdict":"vulnerable"},
{"component":"","file":"proxy/cmd/caveman-proxy/main.go","lines":[370,370],"algorithm":"TLS","what":"protocol","verdict":"vulnerable"},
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
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[46,46],"algorithm":"unknown","what":"certificate","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[53,53],"algorithm":"ECDSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[56,56],"algorithm":"ECDSA","what":"certificate","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[60,60],"algorithm":"ECDSA","what":"key","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[108,108],"algorithm":"unknown","what":"certificate","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[171,171],"algorithm":"TLS","what":"protocol","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[184,184],"algorithm":"TLS","what":"protocol","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[246,246],"algorithm":"unknown","what":"certificate","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[300,300],"algorithm":"unknown","what":"certificate","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[329,329],"algorithm":"ECDSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[332,332],"algorithm":"ECDSA","what":"certificate","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[336,336],"algorithm":"unknown","what":"certificate","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[343,343],"algorithm":"unknown","what":"certificate","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[349,349],"algorithm":"unknown","what":"certificate","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[46,46],"algorithm":"ECDSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[49,49],"algorithm":"ECDSA","what":"certificate","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[50,50],"algorithm":"unknown","what":"certificate","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[52,52],"algorithm":"ECDSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[53,54],"algorithm":"ECDSA","what":"certificate","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[58,58],"algorithm":"unknown","what":"certificate","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[59,59],"algorithm":"ECDSA","what":"key","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[71,71],"algorithm":"ECDSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[81,81],"algorithm":"ECDSA","what":"signature","verdict":"vulnerable"},
{"component":"","file":"shared/platform/cabundle/cabundle_test.go","lines":[19,19],"algorithm":"ECDSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"shared/platform/cabundle/cabundle_test.go","lines":[24,24],"algorithm":"ECDSA","what":"certificate","verdict":"vulnerable"},
{"component":"","file":"shared/platform/postgresconfig/postgresconfig_test.go","lines":[128,128],"algorithm":"unknown","what":"certificate","verdict":"vulnerable"},
{"component":"","file":"shared/platform/postgresconfig/postgresconfig_test.go","lines":[209,209],"algorithm":"unknown","what":"certificate","verdict":"vulnerable"}
]}
```