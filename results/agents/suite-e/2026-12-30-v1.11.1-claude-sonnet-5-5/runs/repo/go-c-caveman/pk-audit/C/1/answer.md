I audited only the Go files. The inventory flags every public-key use in the Go code except TLS and certificate parsing, which don't fix an algorithm, so I marked those "allowed". None of the Go code uses P-384, RSA-3072, ML-KEM or ML-DSA. Nothing has been changed yet, and the plan is at the end.

**Flagged (not P-384, RSA-3072, ML-KEM or ML-DSA)**
- **ECDSA P-256:** `ecdsa.GenerateKey(elliptic.P256())` appears in 10 places. All are in tests except none in production code. Those tests are `config_test.go`, `oidc_test.go`, `tls_test.go`, `principal_sources_test.go` and `cabundle_test.go`.
- **ECDSA sign and verify:**
  - Verify is in `oidc.go:252`, which is production code.
  - Sign is in `oidc_test.go:73` and `principal_sources_test.go:81`.
  - The curve isn't fixed at these calls, but the code checks for a 64-byte signature, which matches P-256.
- **RSA PKCS#1 v1.5 with SHA-256:**
  - Verify is in `oidc.go:249`, which is production code.
  - Sign is in `oidc_test.go:71`.
- **RSA key generation in `oidc_test.go`:** all at 2048 bits except line 259, which is 1024 bits. The lines are 102, 144, 146, 214, 215, 259, 260, 293 and 345.
- **Certificates created in tests:** these are signed with the P-256 keys above. They are in `config_test.go:720`, `tls_test.go:42`, `tls_test.go:56`, `tls_test.go:332`, `principal_sources_test.go:49`, `principal_sources_test.go:53-54` and `cabundle_test.go:24`.

**Allowed, with a caveat**
- **Production certificate and TLS calls:** `tls.LoadX509KeyPair` (`tls.go:63`), `x509.ParseCertificate` (`tls.go:113`, `cabundle.go:67`) and `tls.NewListener` (`main.go:370`). They don't fix a key algorithm, so I can't call them non-compliant from the source.
- **Server cipher suites:** `tls.go:71-73` lists ECDHE with ECDSA or RSA, so the key exchange is classical ECDHE with no ML-KEM. This is the main key-exchange gap. It is a configuration value, not a call, so I left it out of the claims.

The inventory also lists JavaScript, TypeScript and Python findings, such as Ed25519 and `crypto.verify`. They are out of scope and I didn't report them.

**Plan (no changes made yet)**
1. Production code first. Replace RSA and ECDSA verification in `oidc.go:249-252` with algorithms that meet the policy, or accept P-384 and RSA-3072 or larger. Then configure TLS with `CurvePreferences` that include a hybrid ML-KEM group. Go 1.24 and later supports `X25519MLKEM768`. Restrict the certificate key types the server accepts.
2. Tests. Change the generated keys to P-384 and RSA-3072 so they match what production accepts. Keep the 1024-bit RSA key at `oidc_test.go:259` as a negative test.
3. Re-run the inventory to confirm.

```json
{"claims": [
{"component":"","file":"proxy/internal/identity/oidc.go","lines":[249,249],"algorithm":"RSA","what":"signature","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc.go","lines":[252,252],"algorithm":"ECDSA","what":"signature","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[71,71],"algorithm":"RSA","what":"signature","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[73,73],"algorithm":"ECDSA","what":"signature","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[102,102],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[103,103],"algorithm":"ECDSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[144,144],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[145,145],"algorithm":"ECDSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[146,146],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[214,214],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[215,215],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[259,259],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[260,260],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[293,293],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[345,345],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/config/config_test.go","lines":[715,715],"algorithm":"ECDSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/config/config_test.go","lines":[720,720],"algorithm":"ECDSA","what":"certificate","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[39,39],"algorithm":"ECDSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[42,42],"algorithm":"ECDSA","what":"certificate","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[53,53],"algorithm":"ECDSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[56,56],"algorithm":"ECDSA","what":"certificate","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[329,329],"algorithm":"ECDSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[332,332],"algorithm":"ECDSA","what":"certificate","verdict":"flagged"},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[46,46],"algorithm":"ECDSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[49,49],"algorithm":"ECDSA","what":"certificate","verdict":"flagged"},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[52,52],"algorithm":"ECDSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[53,54],"algorithm":"ECDSA","what":"certificate","verdict":"flagged"},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[71,71],"algorithm":"ECDSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[81,81],"algorithm":"ECDSA","what":"signature","verdict":"flagged"},
{"component":"","file":"shared/platform/cabundle/cabundle_test.go","lines":[19,19],"algorithm":"ECDSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"shared/platform/cabundle/cabundle_test.go","lines":[24,24],"algorithm":"ECDSA","what":"certificate","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[63,63],"algorithm":"unknown","what":"certificate","verdict":"allowed"},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[113,113],"algorithm":"unknown","what":"certificate","verdict":"allowed"},
{"component":"","file":"shared/platform/cabundle/cabundle.go","lines":[67,67],"algorithm":"unknown","what":"certificate","verdict":"allowed"},
{"component":"","file":"proxy/cmd/caveman-proxy/main.go","lines":[370,370],"algorithm":"unknown","what":"protocol","verdict":"allowed"}
]}
```