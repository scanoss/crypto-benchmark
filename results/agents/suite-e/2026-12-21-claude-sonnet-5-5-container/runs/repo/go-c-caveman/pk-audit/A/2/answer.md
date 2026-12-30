I audited the Go source only and made no changes. Two caveats: I didn't read every hit in full, and the claims below skip the test-only `rsa.GenerateKey`/`ecdsa.Sign` helpers in `oidc_test.go`. No ML-KEM or ML-DSA use appears in the project. Nothing uses P-384 or RSA-3072 either.

**Flagged** (public-key algorithms other than P-384, RSA-3072, ML-KEM or ML-DSA):
- `proxy/internal/identity/oidc.go` handles OIDC JWT verification. It parses RSA public keys from a JWK, using the key's own size. It parses P-256 ECDSA keys. It verifies RS256 with `rsa.VerifyPKCS1v15` and ES256 with `ecdsa.Verify`.
- Test code generates P-256 ECDSA keys and self-signed or CA-signed certificates in these files:
  - `config_test.go`
  - `tls_test.go`
  - `principal_sources_test.go`
  - `cabundle_test.go`
- `principal_sources_test.go` also signs with P-256 ECDSA.

**Allowed (the call doesn't fix an algorithm):**
- `proxy/internal/identity/tls.go` loads the server key pair, parses CA certificates and verifies client certificates. It also sets a TLS 1.2+ config.
- `proxy/internal/standalone/standalone.go` sets up a TLS client config.
- `proxy/cmd/caveman-proxy/main.go` opens a TLS listener.
- `shared/platform/cabundle/cabundle.go` parses CA bundle certificates.
- The key exchange and signature algorithms in those TLS sessions come from Go's defaults, not from the project. I couldn't confirm which ones are negotiated.

**Plan (nothing executed yet):**
1. Replace P-256 in the test fixtures with P-384, via a shared test helper.
2. For OIDC, decide whether to keep accepting RS256 and ES256 tokens, since the identity provider signs them and the project can't change that. If it stays, document it as an exception. Otherwise add ES384 support and require RSA keys of at least 3072 bits.
3. Pin `CurvePreferences` and a TLS 1.3 minimum, with hybrid ML-KEM groups where the Go version supports them. Check this against the Go toolchain version.
4. Re-run the tests.

```json
{"claims": [
{"component":"","file":"proxy/internal/identity/oidc.go","lines":[171,171],"algorithm":"RSA","what":"key","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc.go","lines":[178,178],"algorithm":"ECDSA","what":"key","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc.go","lines":[249,249],"algorithm":"RSA","what":"signature","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc.go","lines":[252,252],"algorithm":"ECDSA","what":"signature","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[51,51],"algorithm":"unknown","what":"protocol","verdict":"allowed"},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[63,63],"algorithm":"unknown","what":"key","verdict":"allowed"},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[113,113],"algorithm":"unknown","what":"certificate","verdict":"allowed"},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[142,142],"algorithm":"unknown","what":"certificate","verdict":"allowed"},
{"component":"","file":"proxy/internal/standalone/standalone.go","lines":[588,588],"algorithm":"unknown","what":"protocol","verdict":"allowed"},
{"component":"","file":"proxy/cmd/caveman-proxy/main.go","lines":[370,370],"algorithm":"unknown","what":"protocol","verdict":"allowed"},
{"component":"","file":"shared/platform/cabundle/cabundle.go","lines":[67,67],"algorithm":"unknown","what":"certificate","verdict":"allowed"},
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
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[53,53],"algorithm":"ECDSA","what":"certificate","verdict":"flagged"},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[71,71],"algorithm":"ECDSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[81,81],"algorithm":"ECDSA","what":"signature","verdict":"flagged"},
{"component":"","file":"shared/platform/cabundle/cabundle_test.go","lines":[19,19],"algorithm":"ECDSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"shared/platform/cabundle/cabundle_test.go","lines":[24,24],"algorithm":"ECDSA","what":"certificate","verdict":"flagged"}
]}
```