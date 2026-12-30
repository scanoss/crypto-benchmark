**The repository is not ready for post-quantum cryptography.** Every public-key use in the Go code is RSA or ECDSA (P-256), and a quantum computer breaks both. I found no post-quantum algorithms (ML-KEM, ML-DSA or similar) anywhere in the inventory.

I did not read the source files themselves. This list comes from the scanner's inventory entries for the project's `.go` files, including test files. I left out the `.mjs`, `.ts` and `.py` files, which are out of scope. That includes the Ed25519 and P-256 uses in the Node and TypeScript code.

**Production code that runs from `runServe` (the proxy's main entry point)**
- `proxy/internal/identity/oidc.go:178` parses an ECDSA P-256 public key from an OIDC key set (JWKS).
- `proxy/internal/identity/tls.go:63` loads the server certificate and key pair.
- `proxy/internal/identity/tls.go:67-78` configures the TLS server for ECDHE key exchange with ECDSA or RSA certificates. Those handshakes are quantum-breakable.
- `proxy/internal/identity/tls.go:113` and `shared/platform/cabundle/cabundle.go:67` parse X.509 certificates, which are signed with RSA or ECDSA.
- `proxy/cmd/caveman-proxy/main.go:370` opens the TLS listener.
- `proxy/internal/standalone/standalone.go:588` configures the TLS client.
- `shared/platform/postgresconfig/postgresconfig.go:67` loads CA certificates from PEM.

**Signature verification in `oidc.go`**
- `proxy/internal/identity/oidc.go:249` verifies RSA PKCS#1 v1.5 with SHA-256.
- `proxy/internal/identity/oidc.go:252` verifies ECDSA.
- The scanner marks both as unreachable, even though the OIDC key parsing at line 178 is reachable.

**Test code (all marked unreachable)**
- RSA keys are generated in `oidc_test.go` at lines 102, 144, 146, 214, 215, 259 (1024-bit), 260, 293 and 345.
- RSA signing and ECDSA signing are in `oidc_test.go` at lines 71 and 73, and in `principal_sources_test.go:81`.
- ECDSA P-256 keys are generated in `config_test.go:715`, `tls_test.go` (lines 39, 53, 329), `principal_sources_test.go` (lines 46, 52, 71), `cabundle_test.go:19` and `oidc_test.go` (lines 103, 145).
- EC private keys are serialized at `tls_test.go:60` and `principal_sources_test.go:59`.
- Certificates are created and parsed at the lines listed in the claims below.

```json
{"claims": [
{"component":"","file":"proxy/internal/identity/oidc.go","lines":[178,178],"algorithm":"ECDSA","what":"key","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/oidc.go","lines":[249,249],"algorithm":"RSA","what":"signature","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/oidc.go","lines":[252,252],"algorithm":"ECDSA","what":"signature","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[63,63],"algorithm":"unknown","what":"certificate","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[67,78],"algorithm":"ECDH","what":"protocol","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[113,113],"algorithm":"unknown","what":"certificate","verdict":"vulnerable"},
{"component":"","file":"proxy/cmd/caveman-proxy/main.go","lines":[370,370],"algorithm":"unknown","what":"protocol","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/standalone/standalone.go","lines":[588,588],"algorithm":"unknown","what":"protocol","verdict":"vulnerable"},
{"component":"","file":"shared/platform/cabundle/cabundle.go","lines":[67,67],"algorithm":"unknown","what":"certificate","verdict":"vulnerable"},
{"component":"","file":"shared/platform/postgresconfig/postgresconfig.go","lines":[67,67],"algorithm":"unknown","what":"certificate","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/config/config_test.go","lines":[715,715],"algorithm":"ECDSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/config/config_test.go","lines":[720,720],"algorithm":"unknown","what":"certificate","verdict":"vulnerable"},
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
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[42,42],"algorithm":"unknown","what":"certificate","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[53,53],"algorithm":"ECDSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[56,56],"algorithm":"unknown","what":"certificate","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[60,60],"algorithm":"ECDSA","what":"key","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[329,329],"algorithm":"ECDSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[332,332],"algorithm":"unknown","what":"certificate","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[46,46],"algorithm":"ECDSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[49,49],"algorithm":"unknown","what":"certificate","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[52,52],"algorithm":"ECDSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[53,54],"algorithm":"unknown","what":"certificate","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[59,59],"algorithm":"ECDSA","what":"key","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[71,71],"algorithm":"ECDSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[81,81],"algorithm":"ECDSA","what":"signature","verdict":"vulnerable"},
{"component":"","file":"shared/platform/cabundle/cabundle_test.go","lines":[19,19],"algorithm":"ECDSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"shared/platform/cabundle/cabundle_test.go","lines":[24,24],"algorithm":"unknown","what":"certificate","verdict":"vulnerable"}
]}
```