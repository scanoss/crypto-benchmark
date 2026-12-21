No, the repository is not ready for post-quantum cryptography. Its Go code uses only RSA and ECDSA (P-256) for public-key cryptography, and a quantum computer breaks both. I found no post-quantum algorithms (ML-KEM, ML-DSA and the like) anywhere in the Go source.

I read these uses from the inventory and a text search, and did not read the surrounding code in each file. I left out the JavaScript, Python and other non-Go files.

**Production code (reachable from `caveman-proxy`)**
- `proxy/internal/identity/oidc.go:171` builds an RSA public key from the JWKS, the identity provider's published signing keys.
- `proxy/internal/identity/oidc.go:178` parses an ECDSA P-256 public key from the JWKS.
- `proxy/internal/identity/oidc.go:249` verifies RSA PKCS#1 v1.5 with SHA-256. This is the JWT signature check. The scanner marks it unreachable, but it is the verify path for the key built at line 171.
- `proxy/internal/identity/oidc.go:252` verifies an ECDSA P-256 JWT signature, with the same unreachable flag from the scanner.
- `proxy/internal/identity/tls.go:63` loads the server's X.509 key pair with `tls.LoadX509KeyPair`.
- `proxy/internal/identity/tls.go:113` parses the client CA certificates (X.509).
- `proxy/internal/identity/tls.go:138` verifies client certificate chains.
- `proxy/internal/identity/tls.go:51`, `tls.go:68` and `tls.go:71-73` configure the TLS server for TLS 1.2 or later with ECDHE key exchange and ECDSA or RSA certificates. All of these are quantum-breakable.
- `proxy/cmd/caveman-proxy/main.go:370` opens the TLS listener.
- `proxy/internal/standalone/standalone.go:588` sets up the outbound TLS client.
- `shared/platform/cabundle/cabundle.go:67` parses CA certificates.
- `shared/platform/cabundle/cabundle.go:32` loads the system certificate pool (`x509.SystemCertPool`).

**Test code (RSA and ECDSA keys, certificates and signatures)**
- `proxy/internal/config/config_test.go:715` generates an ECDSA key, and line 720 creates a certificate.
- `proxy/internal/identity/oidc_test.go`:
  - RSA keys are generated at lines 102, 144, 146, 214, 215, 260, 293 and 345 (2048-bit), and at line 259 (1024-bit).
  - ECDSA P-256 keys are generated at lines 103 and 145.
  - RSA signing is at line 71 and ECDSA signing at line 73.
  - Line 170 serializes an RSA public key.
- `proxy/internal/identity/tls_test.go`: ECDSA keys are generated at lines 39, 53 and 329. Certificates are created at lines 42, 56 and 332. Line 60 serializes an EC private key. The TLS test servers and clients are at lines 99, 171, 184 and 243.
- `proxy/internal/standalone/principal_sources_test.go`: ECDSA keys are generated at lines 46, 52 and 71, and certificates at lines 49 and 53. Line 59 serializes an EC private key, and line 81 signs with ECDSA.
- `shared/platform/cabundle/cabundle_test.go:19` generates an ECDSA key, and line 24 creates a certificate.

The Go code has no post-quantum or hybrid key exchange configured. The TLS settings pin the older ECDHE cipher suites rather than a post-quantum option.

In the block below, the P-256 `ecdsa.GenerateKey` calls are keys and the `x509.CreateCertificate` calls are certificates. The TLS uses at `tls.go:51`, `tls.go:68` and `tls.go:71-73` are listed as protocol claims. The system certificate pool load at `cabundle.go:32` is not included as a claim.

```json
{"claims": [
{"component":"","file":"proxy/internal/identity/oidc.go","lines":[171,171],"algorithm":"RSA","what":"key","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/oidc.go","lines":[178,178],"algorithm":"ECDSA","what":"key","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/oidc.go","lines":[249,249],"algorithm":"RSA","what":"signature","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/oidc.go","lines":[252,252],"algorithm":"ECDSA","what":"signature","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[63,63],"algorithm":"unknown","what":"certificate","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[113,113],"algorithm":"unknown","what":"certificate","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[138,138],"algorithm":"unknown","what":"certificate","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[51,51],"algorithm":"TLS","what":"protocol","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[68,68],"algorithm":"TLS","what":"protocol","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[71,73],"algorithm":"ECDHE","what":"key-exchange","verdict":"vulnerable"},
{"component":"","file":"proxy/cmd/caveman-proxy/main.go","lines":[370,370],"algorithm":"TLS","what":"protocol","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/standalone/standalone.go","lines":[588,588],"algorithm":"TLS","what":"protocol","verdict":"vulnerable"},
{"component":"","file":"shared/platform/cabundle/cabundle.go","lines":[67,67],"algorithm":"unknown","what":"certificate","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/config/config_test.go","lines":[715,715],"algorithm":"ECDSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/config/config_test.go","lines":[720,720],"algorithm":"ECDSA","what":"certificate","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[71,71],"algorithm":"RSA","what":"signature","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[73,73],"algorithm":"ECDSA","what":"signature","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[102,102],"algorithm":"RSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[103,103],"algorithm":"ECDSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[144,144],"algorithm":"RSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[145,145],"algorithm":"ECDSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[146,146],"algorithm":"RSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[170,170],"algorithm":"RSA","what":"key","verdict":"vulnerable"},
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
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[60,60],"algorithm":"ECDSA","what":"key","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[99,99],"algorithm":"TLS","what":"protocol","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[171,171],"algorithm":"TLS","what":"protocol","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[184,184],"algorithm":"TLS","what":"protocol","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[243,243],"algorithm":"TLS","what":"protocol","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[329,329],"algorithm":"ECDSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[332,332],"algorithm":"ECDSA","what":"certificate","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[46,46],"algorithm":"ECDSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[49,49],"algorithm":"ECDSA","what":"certificate","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[52,52],"algorithm":"ECDSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[53,54],"algorithm":"ECDSA","what":"certificate","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[59,59],"algorithm":"ECDSA","what":"key","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[71,71],"algorithm":"ECDSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[81,81],"algorithm":"ECDSA","what":"signature","verdict":"vulnerable"},
{"component":"","file":"shared/platform/cabundle/cabundle_test.go","lines":[19,19],"algorithm":"ECDSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"shared/platform/cabundle/cabundle_test.go","lines":[24,24],"algorithm":"ECDSA","what":"certificate","verdict":"vulnerable"}
]}
```