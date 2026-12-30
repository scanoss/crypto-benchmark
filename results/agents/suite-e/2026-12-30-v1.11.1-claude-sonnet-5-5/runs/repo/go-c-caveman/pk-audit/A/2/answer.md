I read the source only and changed nothing. Verdicts follow your rule: P-384, RSA-3072, ML-KEM and ML-DSA are allowed, and every other public-key algorithm is flagged.

**Inventory**
- **No allowed algorithms.** I found no P-384, RSA-3072, ML-KEM or ML-DSA anywhere in the Go code.
- **OIDC token verification** (`proxy/internal/identity/oidc.go`):
  - It parses RSA and P-256 JWKs.
  - It verifies RS256 (RSA PKCS#1 v1.5 with SHA-256) and ES256 (ECDSA P-256 with SHA-256) signatures.
  - The RSA key size is not fixed in the call, so I flagged it. The tests suggest keys under 2048 bits are rejected.
- **TLS listener** (`proxy/internal/identity/tls.go`): it loads the server key pair and parses CA certificates. The TLS config sets a minimum of TLS 1.2 and no curve or algorithm preferences. The key exchange and signature algorithms are therefore whatever the loaded certificate and Go's defaults give. The call doesn't fix an algorithm, so I flagged these as unknown.
- **Tests**:
  - They generate P-256 ECDSA keys and self-signed or CA-signed certificates.
  - They generate RSA-2048 keys, plus one RSA-1024 key.
  - They sign with RSA PKCS#1 v1.5 and ECDSA.
  - They also run TLS dial and listen sessions.
- **Hashing:** several files use SHA-256 and `crypto/rand`. I left these out of the claims, since the question covers key exchange, signatures and certificates.

**Plan (nothing changed yet)**
1. Replace P-256 and RSA-2048 in the OIDC verifier with P-384 and RSA-3072 where the identity provider supports them. ML-DSA JWS support depends on the identity provider, so the verifier would need to accept more than one algorithm during the transition.
2. Set explicit TLS curve preferences with hybrid ML-KEM (X25519MLKEM768) and use P-384 or RSA-3072 server certificates. Raise the minimum to TLS 1.3 if clients allow it.
3. Switch the test fixtures to P-384 or RSA-3072. Keep the weak-key tests (RSA-1024) as negative cases.
4. Run the tests and review the result before merging.

Several test files make the same kind of call. I listed the main ones and did not list every duplicate.

```json
{"claims": [
{"component":"","file":"proxy/internal/identity/oidc.go","lines":[171,171],"algorithm":"RSA","what":"key","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc.go","lines":[178,178],"algorithm":"ECDSA","what":"key","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc.go","lines":[249,249],"algorithm":"RSA","what":"signature","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc.go","lines":[252,252],"algorithm":"ECDSA","what":"signature","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[63,63],"algorithm":"unknown","what":"key","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[113,113],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[51,51],"algorithm":"unknown","what":"protocol","verdict":"flagged"},
{"component":"","file":"proxy/cmd/caveman-proxy/main.go","lines":[370,370],"algorithm":"unknown","what":"protocol","verdict":"flagged"},
{"component":"","file":"shared/platform/cabundle/cabundle.go","lines":[67,67],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"proxy/internal/standalone/standalone.go","lines":[588,588],"algorithm":"unknown","what":"protocol","verdict":"flagged"},
{"component":"","file":"proxy/internal/config/config_test.go","lines":[715,715],"algorithm":"ECDSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/config/config_test.go","lines":[720,720],"algorithm":"ECDSA","what":"certificate","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[71,71],"algorithm":"RSA","what":"signature","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[73,73],"algorithm":"ECDSA","what":"signature","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[102,102],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[103,103],"algorithm":"ECDSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[259,259],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[170,170],"algorithm":"RSA","what":"key","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[39,39],"algorithm":"ECDSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[42,42],"algorithm":"ECDSA","what":"certificate","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[53,56],"algorithm":"ECDSA","what":"certificate","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[171,171],"algorithm":"unknown","what":"protocol","verdict":"flagged"},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[46,46],"algorithm":"ECDSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[49,49],"algorithm":"ECDSA","what":"certificate","verdict":"flagged"},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[81,81],"algorithm":"ECDSA","what":"signature","verdict":"flagged"},
{"component":"","file":"shared/platform/cabundle/cabundle_test.go","lines":[19,19],"algorithm":"ECDSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"shared/platform/cabundle/cabundle_test.go","lines":[24,24],"algorithm":"ECDSA","what":"certificate","verdict":"flagged"}
]}
```