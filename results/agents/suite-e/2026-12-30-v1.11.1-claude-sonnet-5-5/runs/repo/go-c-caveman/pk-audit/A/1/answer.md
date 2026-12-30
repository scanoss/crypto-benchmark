I found no ML-KEM or ML-DSA use, and no P-384 or RSA-3072 use. Every public-key use below is flagged, apart from the SHA-256 and AWS signing code, which I left out because they aren't public-key. I only ran searches. I haven't opened any files to confirm the line numbers or the surrounding code, and the list is not exhaustive. It leaves out several test-only calls, such as the `rsa.GenerateKey` calls at `oidc_test.go` lines 144–146, 214–215, 260, 293 and 345. I didn't check the TLS key-exchange settings, so those entries say "unknown".

**Production code**
- `oidc.go:171` builds an RSA public key from a JWK. Flagged, because the key size isn't fixed.
- `oidc.go:178` parses a P-256 ECDSA public key. Flagged.
- `oidc.go:249` does RSA PKCS#1 v1.5 verification with SHA-256. Flagged.
- `oidc.go:252` does ECDSA verification, which is P-256 by the 64-byte signature check. Flagged.
- `identity/tls.go:63` loads a certificate and key pair, so the algorithm is unknown. Flagged.
- `identity/tls.go:113` parses an X.509 certificate. Flagged because the algorithm is unknown.
- `identity/tls.go:142` verifies a certificate chain. Flagged because the algorithm is unknown.
- `cabundle.go:67` parses an X.509 certificate. Flagged because the algorithm is unknown.
- `main.go:370` opens a TLS listener, so the key exchange is unknown. Flagged.
- `identity/tls.go:51` and `identity/tls.go:67` build TLS configs (minimum TLS 1.2). Neither fixes a key exchange, so I did not list them as separate claims.

**Test code**
- P-256 ECDSA key generation and certificate creation in `config_test.go`, `tls_test.go`, `principal_sources_test.go` and `cabundle_test.go`. Flagged.
- RSA-2048 and RSA-1024 key generation, plus RSA and ECDSA signing, in `oidc_test.go`. Flagged.
- TLS dial and listen calls in `tls_test.go`, and an ECDSA signature in `principal_sources_test.go:81`. Flagged.

**Plan (nothing changed yet)**
1. Move the OIDC verification in `oidc.go` to accept P-384 and RSA-3072 or larger. Keep the legacy P-256 and RSA paths only if the identity providers need them.
2. Generate P-384 certificates and keys in the identity and test code.
3. Set `CurvePreferences` and the TLS minimum version explicitly. Add hybrid ML-KEM groups once the Go version supports them.
4. Raise the test RSA keys to 3072 bits. Keep the 1024-bit key in `oidc_test.go` only for the weak-key rejection test.
5. Add ML-DSA certificates and signatures when the Go standard library or a dependency supports them.

```json
{"claims": [
{"component":"","file":"proxy/internal/identity/oidc.go","lines":[171,171],"algorithm":"RSA","what":"key","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc.go","lines":[178,178],"algorithm":"ECDSA","what":"key","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc.go","lines":[249,249],"algorithm":"RSA","what":"signature","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc.go","lines":[252,252],"algorithm":"ECDSA","what":"signature","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[63,63],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[113,113],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[142,142],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"shared/platform/cabundle/cabundle.go","lines":[67,67],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"proxy/cmd/caveman-proxy/main.go","lines":[370,370],"algorithm":"unknown","what":"protocol","verdict":"flagged"},
{"component":"","file":"proxy/internal/config/config_test.go","lines":[715,715],"algorithm":"ECDSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/config/config_test.go","lines":[720,720],"algorithm":"ECDSA","what":"certificate","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[71,71],"algorithm":"RSA","what":"signature","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[73,73],"algorithm":"ECDSA","what":"signature","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[102,102],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[103,103],"algorithm":"ECDSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc_test.go","lines":[170,170],"algorithm":"RSA","what":"key","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[39,39],"algorithm":"ECDSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[42,42],"algorithm":"ECDSA","what":"certificate","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[53,53],"algorithm":"ECDSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[56,56],"algorithm":"ECDSA","what":"certificate","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[171,171],"algorithm":"unknown","what":"protocol","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[329,329],"algorithm":"ECDSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[332,332],"algorithm":"ECDSA","what":"certificate","verdict":"flagged"},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[46,46],"algorithm":"ECDSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[49,49],"algorithm":"ECDSA","what":"certificate","verdict":"flagged"},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[71,71],"algorithm":"ECDSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[81,81],"algorithm":"ECDSA","what":"signature","verdict":"flagged"},
{"component":"","file":"shared/platform/cabundle/cabundle_test.go","lines":[19,19],"algorithm":"ECDSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"shared/platform/cabundle/cabundle_test.go","lines":[24,24],"algorithm":"ECDSA","what":"certificate","verdict":"flagged"}
]}
```