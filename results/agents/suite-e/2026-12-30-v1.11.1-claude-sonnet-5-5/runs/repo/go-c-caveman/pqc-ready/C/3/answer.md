**No, this repository is not ready for post-quantum cryptography.** All the public-key cryptography in its Go code is quantum-vulnerable: RSA and ECDSA on P-256, plus X.509 certificates and TLS that rely on them. I found no post-quantum algorithms, such as ML-KEM or ML-DSA.

I used the crypto inventory, then ran a grep over the `.go` files to catch calls the inventory didn't flag. I left out the JavaScript and TypeScript findings (`.mjs`, `.ts`) because they are outside the Go scope.

**Production code**
- `proxy/internal/identity/oidc.go:178` parses an ECDSA P-256 public key from a JWK. It is reachable from `runServe`.
- `proxy/internal/identity/oidc.go:249` verifies RSA PKCS#1 v1.5 with SHA-256 signatures (RS256 JWTs). The scanner marked it unreachable.
- `proxy/internal/identity/oidc.go:252` verifies ECDSA signatures (ES256 JWTs). The scanner marked it unreachable.
- `proxy/internal/identity/tls.go:113` and `shared/platform/cabundle/cabundle.go:67` parse X.509 certificates. The algorithm depends on the certificate, so I list it as unknown.

**Test code**
- RSA keys are generated at `oidc_test.go` lines 102, 144, 146, 214, 215, 259, 260, 293 and 345. Line 259 is a 1024-bit key; the rest are 2048-bit.
- RSA signing is at `oidc_test.go:71`.
- ECDSA P-256 keys are generated at:
  - `oidc_test.go` lines 103 and 145
  - `tls_test.go` lines 39, 53 and 329
  - `principal_sources_test.go` lines 46, 52 and 71
  - `config_test.go:715`
  - `cabundle_test.go:19`
- ECDSA signing is at `oidc_test.go:73` and `principal_sources_test.go:81`.
- Private and public keys are serialized at `tls_test.go:60`, `principal_sources_test.go:59` and `oidc_test.go:170`.
- Certificates are created at `config_test.go:720`, `tls_test.go:42`, `tls_test.go:56`, `tls_test.go:332`, `principal_sources_test.go:49`, `principal_sources_test.go:53` and `cabundle_test.go:24`.

Two things I did not claim:
- `oidc.go:171` builds an `rsa.PublicKey` as a struct literal, which is not a cryptographic call.
- The TLS configs at `tls.go:51`, `tls.go:67` and `standalone.go:588` set a TLS 1.2 minimum, so those connections use classical key exchange. I didn't list them because they are configuration values, not calls.

**Migration priority:** the JWT verification in `oidc.go` and the TLS and certificate handling are the real exposure. The rest is test fixtures.

```json
{"claims": [
{"component":"","file":"proxy/internal/identity/oidc.go","lines":[178,178],"algorithm":"ECDSA","what":"key","verdict":""},
{"component":"","file":"proxy/internal/identity/oidc.go","lines":[249,249],"algorithm":"RSA","what":"signature","verdict":""},
{"component":"","file":"proxy/internal/identity/oidc.go","lines":[252,252],"algorithm":"ECDSA","what":"signature","verdict":""},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[113,113],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"shared/platform/cabundle/cabundle.go","lines":[67,67],"algorithm":"unknown","what":"certificate","verdict":""},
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
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[53,53],"algorithm":"ECDSA","what":"key-generation","verdict":""},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[56,56],"algorithm":"ECDSA","what":"certificate","verdict":""},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[60,60],"algorithm":"ECDSA","what":"key","verdict":""},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[329,329],"algorithm":"ECDSA","what":"key-generation","verdict":""},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[332,332],"algorithm":"ECDSA","what":"certificate","verdict":""},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[46,46],"algorithm":"ECDSA","what":"key-generation","verdict":""},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[49,49],"algorithm":"ECDSA","what":"certificate","verdict":""},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[52,52],"algorithm":"ECDSA","what":"key-generation","verdict":""},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[53,53],"algorithm":"ECDSA","what":"certificate","verdict":""},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[59,59],"algorithm":"ECDSA","what":"key","verdict":""},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[71,71],"algorithm":"ECDSA","what":"key-generation","verdict":""},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[81,81],"algorithm":"ECDSA","what":"signature","verdict":""},
{"component":"","file":"proxy/internal/config/config_test.go","lines":[715,715],"algorithm":"ECDSA","what":"key-generation","verdict":""},
{"component":"","file":"proxy/internal/config/config_test.go","lines":[720,720],"algorithm":"ECDSA","what":"certificate","verdict":""},
{"component":"","file":"shared/platform/cabundle/cabundle_test.go","lines":[19,19],"algorithm":"ECDSA","what":"key-generation","verdict":""},
{"component":"","file":"shared/platform/cabundle/cabundle_test.go","lines":[24,24],"algorithm":"ECDSA","what":"certificate","verdict":""}
]}
```