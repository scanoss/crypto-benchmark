I built this inventory from the scanner's findings and did not open the source files myself. Nothing has been changed. Only the Go files are in scope.

**What the scan found**
- **Key exchange:** The proxy's TLS server (`proxy/internal/identity/tls.go:71-73`) offers ECDHE cipher suites with ECDSA or RSA authentication. The curve isn't pinned, so this is ECDHE with Go's default curves, not P-384 or ML-KEM. It is flagged. TLS 1.2 is the minimum version, and no ML-KEM is configured anywhere.
- **Signatures:**
  - `proxy/internal/identity/oidc.go` parses an ECDSA P-256 public key (line 178). It verifies RSA PKCS#1 v1.5 with SHA-256 (line 249) and ECDSA (line 252). The scanner marks the two verify calls as unreachable.
  - The tests generate ECDSA P-256 keys, RSA-2048 keys and one RSA-1024 key, and they sign with RSA and ECDSA.
  - All of these are flagged. RSA-2048 and RSA-1024 are below RSA-3072, and P-256 is not P-384.
- **Certificates:**
  - Reachable production code loads and parses X.509 certificates (`tls.go:63` and `:113`, `cabundle.go:67`). The key algorithm of those certificates isn't fixed in code, so I report them as "unknown". I flagged them because I can't confirm they are P-384 or RSA-3072. Check what certificates are deployed.
  - The test code creates certificates from P-256 keys, and those are flagged.
- **Allowed:** I found nothing that uses P-384, RSA-3072, ML-KEM or ML-DSA, so no claim is "allowed".
- **Out of scope:** The Node/Python findings (Ed25519 and others) are not Go files. Hash-only findings (SHA-256) aren't public-key algorithms.

**Plan (nothing changed yet)**
1. **TLS server:** In `tls.go`, set `CurvePreferences` to a hybrid X25519MLKEM768 group, with P-384 as the classical fallback. Raise the minimum version to TLS 1.3. Check that the Go version in use supports the hybrid group.
2. **Server and client certificates:** Move to P-384 or RSA-3072 now, and to ML-DSA once Go's `crypto/x509` supports it. Add a startup check in `loadClientCA` and `Reload` that rejects keys that are too weak or the wrong type.
3. **OIDC verification:** In `oidc.go`, keep accepting what identity providers actually issue (RS256 and ES256 JWKS). Reject RSA keys smaller than 3072 bits where policy allows. Record this as a known external dependency on the identity provider's algorithms.
4. **Tests:** Change the test key generation to P-384 and RSA-3072. Keep the RSA-1024 key in `oidc_test.go:259`, because it is a deliberate weak-key test case.
5. **Verification:** Run `go test ./...` after each step.

```json
{"claims": [
{"component":"","file":"proxy/internal/identity/tls.go","lines":[71,73],"algorithm":"ECDHE","what":"key-exchange","verdict":"flagged"},
{"component":"","file":"proxy/cmd/caveman-proxy/main.go","lines":[370,370],"algorithm":"unknown","what":"protocol","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[63,63],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[113,113],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"shared/platform/cabundle/cabundle.go","lines":[67,67],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/oidc.go","lines":[178,178],"algorithm":"ECDSA","what":"key","verdict":"flagged"},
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
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[39,39],"algorithm":"ECDSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[42,42],"algorithm":"ECDSA","what":"certificate","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[53,53],"algorithm":"ECDSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[56,56],"algorithm":"ECDSA","what":"certificate","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[60,60],"algorithm":"ECDSA","what":"key","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[329,329],"algorithm":"ECDSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[332,332],"algorithm":"ECDSA","what":"certificate","verdict":"flagged"},
{"component":"","file":"proxy/internal/config/config_test.go","lines":[715,715],"algorithm":"ECDSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/config/config_test.go","lines":[720,720],"algorithm":"ECDSA","what":"certificate","verdict":"flagged"},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[46,46],"algorithm":"ECDSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[49,49],"algorithm":"ECDSA","what":"certificate","verdict":"flagged"},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[52,52],"algorithm":"ECDSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[53,54],"algorithm":"ECDSA","what":"certificate","verdict":"flagged"},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[59,59],"algorithm":"ECDSA","what":"key","verdict":"flagged"},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[71,71],"algorithm":"ECDSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[81,81],"algorithm":"ECDSA","what":"signature","verdict":"flagged"},
{"component":"","file":"shared/platform/cabundle/cabundle_test.go","lines":[19,19],"algorithm":"ECDSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"shared/platform/cabundle/cabundle_test.go","lines":[24,24],"algorithm":"ECDSA","what":"certificate","verdict":"flagged"}
]}
```