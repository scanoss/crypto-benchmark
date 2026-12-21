I audited the Go source only. I found no P-384, RSA-3072, ML-KEM or ML-DSA use anywhere, so every key-exchange and signature use is flagged. The inventory covers 443 findings, and I read the signature, public-key encryption, certificate and protocol findings. I didn't read the other findings (hashes, random-number generators and so on), because they aren't public-key uses. I found no standalone key-agreement calls.

**Plan (nothing has been changed)**
1. **Production code first.**
   - `oidc.go:178` parses a P-256 key for OIDC verification. Accept P-384 JWKs (ES384) and stop assuming P-256.
   - `oidc.go:249` verifies RSA PKCS#1 v1.5 signatures. Require keys of at least 3072 bits.
   - `oidc.go:252` verifies ECDSA signatures as a fixed 64-byte P-256 signature. Move it to the P-384 size.
2. **TLS server** (`proxy/internal/identity/tls.go:71-73`).
   - The cipher suites are ECDHE with ECDSA or RSA, and they don't fix a curve.
   - Restrict the curves to P-384.
   - Require certificates with P-384 or RSA-3072 keys.
   - Add hybrid ML-KEM key exchange (X25519MLKEM768, if the Go version supports it), and plan for ML-DSA certificates once they are supported.
   - Raise the minimum TLS version to 1.3 where clients allow.
3. **Tests.**
   - Change the P-256 and RSA-1024/2048 test keys and certificates to P-384 or RSA-3072.
   - Keep the RSA-1024 key at `oidc_test.go:259`, because it is a deliberate weak-key negative test.
4. **Certificate handling.** Parsing and verification calls don't fix an algorithm, so the code doesn't need changing. Check the CA bundle and client CA key types at deployment.

**Findings**
- **ECDSA P-256 (flagged):** key generation in the tests (`config_test.go`, `oidc_test.go`, `tls_test.go`, `principal_sources_test.go`, `cabundle_test.go`), plus the production key parse at `oidc.go:178`.
- **ECDSA sign and verify (flagged):** `oidc.go:252`, `oidc_test.go:73`, `principal_sources_test.go:81`.
- **RSA (flagged):** key generation at 2048 bits, and at 1024 bits at `oidc_test.go:259`. RSA PKCS#1 v1.5 with SHA-256 is used at `oidc.go:249` and `oidc_test.go:71`.
- **TLS key exchange (flagged):** the ECDHE cipher suites in `tls.go`.
- **Certificates:** the algorithm isn't fixed, so I marked these allowed.

The `.mjs` and Python findings are outside the scope you set, so I left them out.

```json
{"claims": [
{"component":"","file":"proxy/internal/config/config_test.go","lines":[715,715],"algorithm":"ECDSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc.go","lines":[178,178],"algorithm":"ECDSA","what":"key","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc.go","lines":[249,249],"algorithm":"RSA","what":"signature","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc.go","lines":[252,252],"algorithm":"ECDSA","what":"signature","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[71,71],"algorithm":"RSA","what":"signature","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[73,73],"algorithm":"ECDSA","what":"signature","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[103,103],"algorithm":"ECDSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[145,145],"algorithm":"ECDSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[102,102],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[144,144],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[146,146],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[214,214],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[215,215],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[259,259],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[260,260],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[293,293],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[345,345],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[39,39],"algorithm":"ECDSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[53,53],"algorithm":"ECDSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[60,60],"algorithm":"ECDSA","what":"key","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[329,329],"algorithm":"ECDSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[46,46],"algorithm":"ECDSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[52,52],"algorithm":"ECDSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[59,59],"algorithm":"ECDSA","what":"key","verdict":"flagged"},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[71,71],"algorithm":"ECDSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[81,81],"algorithm":"ECDSA","what":"signature","verdict":"flagged"},
{"component":"","file":"shared/platform/cabundle/cabundle_test.go","lines":[19,19],"algorithm":"ECDSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[71,71],"algorithm":"ECDHE","what":"key-exchange","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[72,72],"algorithm":"ECDHE","what":"key-exchange","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[73,73],"algorithm":"ECDHE","what":"key-exchange","verdict":"flagged"},
{"component":"","file":"proxy/cmd/caveman-proxy/main.go","lines":[370,370],"algorithm":"unknown","what":"protocol","verdict":"allowed"},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[63,63],"algorithm":"unknown","what":"certificate","verdict":"allowed"},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[113,113],"algorithm":"unknown","what":"certificate","verdict":"allowed"},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[142,142],"algorithm":"unknown","what":"certificate","verdict":"allowed"},
{"component":"","file":"shared/platform/cabundle/cabundle.go","lines":[67,67],"algorithm":"unknown","what":"certificate","verdict":"allowed"},
{"component":"","file":"proxy/internal/config/config_test.go","lines":[720,720],"algorithm":"unknown","what":"certificate","verdict":"allowed"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[42,42],"algorithm":"unknown","what":"certificate","verdict":"allowed"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[56,56],"algorithm":"unknown","what":"certificate","verdict":"allowed"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[332,332],"algorithm":"unknown","what":"certificate","verdict":"allowed"},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[49,49],"algorithm":"unknown","what":"certificate","verdict":"allowed"},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[53,54],"algorithm":"unknown","what":"certificate","verdict":"allowed"},
{"component":"","file":"shared/platform/cabundle/cabundle_test.go","lines":[24,24],"algorithm":"unknown","what":"certificate","verdict":"allowed"}
]}
```