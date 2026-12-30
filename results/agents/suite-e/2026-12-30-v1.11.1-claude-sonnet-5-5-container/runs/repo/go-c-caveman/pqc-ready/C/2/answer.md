**The repository is not ready for post-quantum cryptography.** Every public-key use in the Go code relies on RSA or elliptic-curve algorithms, which a quantum computer breaks. I found no post-quantum algorithm (ML-KEM, ML-DSA or similar) in the Go source.

Two caveats on how far to trust this list:
- **Source of the list:** I took it from the inventory scanner's findings and a regex search of the `.go` files. I did not open the files themselves.
- **Reachability:** The scanner marks most of these calls unreachable, mainly the test code. Only the OIDC JWK key parsing at `proxy/internal/identity/oidc.go:178` is marked reachable from the proxy's `main`. The RSA/ECDSA verification at `oidc.go:249` and `:252` is marked unreachable.

**Production code**
- **`proxy/internal/identity/oidc.go`:**
  - Line 171 builds an RSA public key from a JWK (RS256).
  - Line 178 parses an ECDSA P-256 public key.
  - Line 249 verifies an RSA PKCS#1 v1.5 signature with SHA-256.
  - Line 252 verifies an ECDSA signature.
- **`proxy/internal/identity/tls.go`:**
  - Lines 51 and 67 set up TLS server configs, so the key exchange and certificates are classical.
  - Line 113 parses an X.509 certificate.
- **`proxy/internal/standalone/standalone.go:588`:** a TLS client config (TLS 1.2 or later).
- **`shared/platform/cabundle/cabundle.go:67`:** parses an X.509 certificate.

**Test code (Go)**
- **RSA key generation** in `proxy/internal/identity/oidc_test.go`:
  - Lines 102, 144, 146, 214, 215, 260, 293 and 345 generate 2048-bit keys.
  - Line 259 generates a 1024-bit key.
  - Line 144 also generates a 2048-bit key.
- **ECDSA P-256 key generation:**
  - `oidc_test.go` lines 103 and 145.
  - `tls_test.go` lines 39, 53 and 329.
  - `principal_sources_test.go` lines 46, 52 and 71.
  - `cabundle_test.go` line 19.
  - `config_test.go` line 715.
- **Signing:** RSA PKCS#1 v1.5 at `oidc_test.go:71`, and ECDSA at `oidc_test.go:73` and `principal_sources_test.go:81`.
- **Certificates:** `x509.CreateCertificate` signs with ECDSA at `config_test.go:720`, `tls_test.go` lines 42, 56 and 332, `principal_sources_test.go:49` and `:53`, and `cabundle_test.go:24`. One more use at `tls_test.go:60` marshals an EC private key.
- **TLS and X.509 handling:** `tls.X509KeyPair` at `tls_test.go` lines 108 and 246, `tls.Dial` at lines 171 and 184, and `x509.ParseCertificate` at lines 46, 300, 336 and 343.

**Outside the Go scope, not listed as claims**
- The JavaScript and TypeScript code also uses Ed25519 and signature verification (`binary-installer`, `receipts`, the SDK). This is also quantum-vulnerable and would need migrating separately.

```json
{"claims": [
{"component":"","file":"proxy/internal/identity/oidc.go","lines":[171,171],"algorithm":"RSA","what":"key","verdict":""},
{"component":"","file":"proxy/internal/identity/oidc.go","lines":[178,178],"algorithm":"ECDSA","what":"key","verdict":""},
{"component":"","file":"proxy/internal/identity/oidc.go","lines":[249,249],"algorithm":"RSA","what":"signature","verdict":""},
{"component":"","file":"proxy/internal/identity/oidc.go","lines":[252,252],"algorithm":"ECDSA","what":"signature","verdict":""},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[51,51],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[67,67],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[113,113],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"proxy/internal/standalone/standalone.go","lines":[588,588],"algorithm":"unknown","what":"protocol","verdict":""},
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
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[108,108],"algorithm":"unknown","what":"key","verdict":""},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[171,171],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[184,184],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[246,246],"algorithm":"unknown","what":"key","verdict":""},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[300,300],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[329,329],"algorithm":"ECDSA","what":"key-generation","verdict":""},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[332,332],"algorithm":"ECDSA","what":"certificate","verdict":""},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[336,336],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[343,343],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[46,46],"algorithm":"ECDSA","what":"key-generation","verdict":""},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[49,49],"algorithm":"ECDSA","what":"certificate","verdict":""},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[50,50],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[52,52],"algorithm":"ECDSA","what":"key-generation","verdict":""},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[53,53],"algorithm":"ECDSA","what":"certificate","verdict":""},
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