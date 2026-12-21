**No, the repository is not ready for post-quantum cryptography.** Every public-key use in the Go code relies on RSA or ECDSA (P-256), and a quantum computer breaks both. I found no post-quantum algorithm anywhere. I scanned only the Go files, as scoped. The `.mjs` and Python findings are out of scope.

**Production code (called from `caveman-proxy`):**
- `proxy/internal/identity/oidc.go:171`: builds an RSA public key from a JWK, for verifying OIDC tokens.
- `proxy/internal/identity/oidc.go:178`: parses an ECDSA P-256 public key.
- `proxy/internal/identity/oidc.go:249`: RSA PKCS#1 v1.5 with SHA-256 signature verification.
- `proxy/internal/identity/oidc.go:252`: ECDSA signature verification. The scanner marks both verify calls unreachable, but they sit in the same token-verification function as the reachable key parsing at lines 171 and 178.
- `proxy/internal/identity/tls.go:63`: loads the server certificate and key (`tls.LoadX509KeyPair`) for the TLS listener. TLS 1.2 or later, using ECDHE key exchange with ECDSA or RSA cipher suites (lines 51, 68, 71–73).
- `proxy/internal/identity/tls.go:113`: parses client CA certificates.
- `proxy/internal/identity/tls.go:142`: certificate chain verification, which relies on classical signatures.
- `shared/platform/cabundle/cabundle.go:67`: parses CA bundle certificates.
- `proxy/cmd/caveman-proxy/main.go:370`: opens the TLS listener.
- `proxy/internal/standalone/standalone.go:588`: TLS client configuration with TLS 1.2 or later.

**Test code only (Go):**
- ECDSA P-256 key generation:
  - `proxy/internal/config/config_test.go:715`
  - `proxy/internal/identity/oidc_test.go:103`
  - `proxy/internal/identity/oidc_test.go:145`
  - `proxy/internal/identity/tls_test.go:39`
  - `proxy/internal/identity/tls_test.go:53`
  - `proxy/internal/identity/tls_test.go:329`
  - `proxy/internal/standalone/principal_sources_test.go:46`
  - `proxy/internal/standalone/principal_sources_test.go:52`
  - `proxy/internal/standalone/principal_sources_test.go:71`
  - `shared/platform/cabundle/cabundle_test.go:19`
- RSA key generation (the 1024-bit key at line 259 is also weak classically):
  - `proxy/internal/identity/oidc_test.go:102`
  - `proxy/internal/identity/oidc_test.go:144`
  - `proxy/internal/identity/oidc_test.go:146`
  - `proxy/internal/identity/oidc_test.go:214`
  - `proxy/internal/identity/oidc_test.go:215`
  - `proxy/internal/identity/oidc_test.go:259`
  - `proxy/internal/identity/oidc_test.go:260`
  - `proxy/internal/identity/oidc_test.go:293`
  - `proxy/internal/identity/oidc_test.go:345`
- Signing:
  - `proxy/internal/identity/oidc_test.go:71`: RSA.
  - `proxy/internal/identity/oidc_test.go:73`: ECDSA.
  - `proxy/internal/standalone/principal_sources_test.go:81`: ECDSA.
- Private key serialization (`x509.MarshalECPrivateKey`):
  - `proxy/internal/identity/tls_test.go:60`
  - `proxy/internal/standalone/principal_sources_test.go:59`
- Public key serialization: `oidc_test.go:170` (`x509.MarshalPKIXPublicKey`, RSA). It is my own grep hit and the scanner did not flag it, so it is the less certain claim.
- Certificate creation (`x509.CreateCertificate`, ECDSA):
  - `proxy/internal/config/config_test.go:720`
  - `proxy/internal/identity/tls_test.go:42`
  - `proxy/internal/identity/tls_test.go:56`
  - `proxy/internal/identity/tls_test.go:332`
  - `proxy/internal/standalone/principal_sources_test.go:49`
  - `proxy/internal/standalone/principal_sources_test.go:53`
  - `shared/platform/cabundle/cabundle_test.go:24`

Only the verification, parsing and TLS paths affect the shipped proxy, so they are the ones to migrate first. In practice that means the OIDC JWT verification (RS256 and ES256) and the TLS certificates. The test-only keys will need replacing when those paths change.

```json
{"claims": [
{"component":"","file":"proxy/internal/identity/oidc.go","lines":[171,171],"algorithm":"RSA","what":"key","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/oidc.go","lines":[178,178],"algorithm":"ECDSA","what":"key","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/oidc.go","lines":[249,249],"algorithm":"RSA","what":"signature","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/oidc.go","lines":[252,252],"algorithm":"ECDSA","what":"signature","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[63,63],"algorithm":"unknown","what":"certificate","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[113,113],"algorithm":"unknown","what":"certificate","verdict":"vulnerable"},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[142,142],"algorithm":"unknown","what":"certificate","verdict":"vulnerable"},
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