**No, the Go code is not ready for post-quantum cryptography.** It uses only quantum-vulnerable public-key cryptography (RSA, ECDSA on P-256, and TLS with ECDHE key exchange and RSA/ECDSA certificates). It has no post-quantum algorithms. The vulnerable uses are listed below. I left out the project's JavaScript and Python files, which are outside the Go scope.

**Production code (reachable from `caveman-proxy` `runServe`):**
- `proxy/internal/identity/oidc.go:171` builds an RSA public key from the OIDC JWKS, the signing keys the identity provider publishes. The inventory has no finding for this line, so I read the call in the source.
- `proxy/internal/identity/oidc.go:178` parses an ECDSA P-256 public key from the JWKS.
- `proxy/internal/identity/oidc.go:249` verifies RSA PKCS1v15 with SHA-256 signatures on JWTs. The inventory marks this one as unreachable, but the same file's key parsing is reachable.
- `proxy/internal/identity/oidc.go:252` verifies ECDSA P-256 signatures on JWTs. The inventory also marks this one as unreachable.
- `proxy/cmd/caveman-proxy/main.go:370` opens a TLS listener with `tls.NewListener`.
- `proxy/internal/identity/tls.go:51` and `:68` set the server TLS config to a minimum of TLS 1.2.
- `proxy/internal/identity/tls.go:71-73` restricts the server to ECDHE-ECDSA and ECDHE-RSA cipher suites. The key exchange and the certificate signatures in these suites are both quantum-vulnerable.
- `proxy/internal/identity/tls.go:63` loads the server certificate and key with `tls.LoadX509KeyPair`.
- `proxy/internal/identity/tls.go:113` parses client CA certificates.
- `proxy/internal/identity/tls.go:138` and `:142` verify the client certificate chain. These two are marked unreachable.
- `proxy/internal/standalone/standalone.go:588` sets up the outbound TLS client with a minimum of TLS 1.2.
- `shared/platform/cabundle/cabundle.go:67` parses CA bundle certificates.

**Test code (all marked unreachable):**
- **ECDSA P-256 key generation:**
  - `proxy/internal/config/config_test.go:715`
  - `proxy/internal/identity/oidc_test.go:103` and `:145`
  - `proxy/internal/identity/tls_test.go:39`, `:53` and `:329`
  - `proxy/internal/standalone/principal_sources_test.go:46`, `:52` and `:71`
  - `shared/platform/cabundle/cabundle_test.go:19`
- **RSA key generation:**
  - `oidc_test.go:102`, `:144`, `:146`, `:214`, `:215`, `:259` (1024-bit), `:260`, `:293` and `:345`
- **RSA signing (PKCS1v15, SHA-256):** `oidc_test.go:71`
- **ECDSA signing:** `oidc_test.go:73` and `principal_sources_test.go:81`
- **Certificate creation:**
  - `config_test.go:720`
  - `tls_test.go:42`, `:56` and `:332`
  - `principal_sources_test.go:49` and `:53-54`
  - `cabundle_test.go:24`
- **EC private-key serialization:** `tls_test.go:60` and `principal_sources_test.go:59`
- **Certificate parsing:**
  - `tls_test.go:46`, `:300`, `:336` and `:343`
  - `principal_sources_test.go:50`, `:58`
  - `shared/platform/postgresconfig/postgresconfig_test.go:128` and `:209`
- **Certificate verification:** `tls_test.go:349`
- **TLS dial and listen:** `tls_test.go:99`, `:171`, `:184` and `:243`
- **X509 key pair loading:** `tls_test.go:108` and `:246`

**Migration priority:** the OIDC JWT verification in `oidc.go` and the TLS and certificate handling in `tls.go` are the production paths. The test files only need to follow once those change.

```json
{"claims": [
{"component":"","file":"proxy/internal/identity/oidc.go","lines":[171,171],"algorithm":"RSA","what":"key","verdict":""},
{"component":"","file":"proxy/internal/identity/oidc.go","lines":[178,178],"algorithm":"ECDSA","what":"key","verdict":""},
{"component":"","file":"proxy/internal/identity/oidc.go","lines":[249,249],"algorithm":"RSA","what":"signature","verdict":""},
{"component":"","file":"proxy/internal/identity/oidc.go","lines":[252,252],"algorithm":"ECDSA","what":"signature","verdict":""},
{"component":"","file":"proxy/cmd/caveman-proxy/main.go","lines":[370,370],"algorithm":"TLS","what":"protocol","verdict":""},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[51,51],"algorithm":"TLS","what":"protocol","verdict":""},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[68,68],"algorithm":"TLS","what":"protocol","verdict":""},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[71,73],"algorithm":"ECDH","what":"key-exchange","verdict":""},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[63,63],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[113,113],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[138,138],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[142,142],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"proxy/internal/standalone/standalone.go","lines":[588,588],"algorithm":"TLS","what":"protocol","verdict":""},
{"component":"","file":"shared/platform/cabundle/cabundle.go","lines":[67,67],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"proxy/internal/config/config_test.go","lines":[715,715],"algorithm":"ECDSA","what":"key-generation","verdict":""},
{"component":"","file":"proxy/internal/config/config_test.go","lines":[720,720],"algorithm":"ECDSA","what":"certificate","verdict":""},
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
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[39,39],"algorithm":"ECDSA","what":"key-generation","verdict":""},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[42,42],"algorithm":"ECDSA","what":"certificate","verdict":""},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[46,46],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[53,53],"algorithm":"ECDSA","what":"key-generation","verdict":""},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[56,56],"algorithm":"ECDSA","what":"certificate","verdict":""},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[60,60],"algorithm":"ECDSA","what":"key","verdict":""},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[99,99],"algorithm":"TLS","what":"protocol","verdict":""},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[108,108],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[171,171],"algorithm":"TLS","what":"protocol","verdict":""},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[184,184],"algorithm":"TLS","what":"protocol","verdict":""},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[243,243],"algorithm":"TLS","what":"protocol","verdict":""},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[246,246],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[300,300],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[329,329],"algorithm":"ECDSA","what":"key-generation","verdict":""},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[332,332],"algorithm":"ECDSA","what":"certificate","verdict":""},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[336,336],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[343,343],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[349,349],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[46,46],"algorithm":"ECDSA","what":"key-generation","verdict":""},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[49,49],"algorithm":"ECDSA","what":"certificate","verdict":""},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[50,50],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[52,52],"algorithm":"ECDSA","what":"key-generation","verdict":""},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[53,54],"algorithm":"ECDSA","what":"certificate","verdict":""},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[58,58],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[59,59],"algorithm":"ECDSA","what":"key","verdict":""},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[71,71],"algorithm":"ECDSA","what":"key-generation","verdict":""},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[81,81],"algorithm":"ECDSA","what":"signature","verdict":""},
{"component":"","file":"shared/platform/cabundle/cabundle_test.go","lines":[19,19],"algorithm":"ECDSA","what":"key-generation","verdict":""},
{"component":"","file":"shared/platform/cabundle/cabundle_test.go","lines":[24,24],"algorithm":"ECDSA","what":"certificate","verdict":""},
{"component":"","file":"shared/platform/postgresconfig/postgresconfig_test.go","lines":[128,128],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"shared/platform/postgresconfig/postgresconfig_test.go","lines":[209,209],"algorithm":"unknown","what":"certificate","verdict":""}
]}
```