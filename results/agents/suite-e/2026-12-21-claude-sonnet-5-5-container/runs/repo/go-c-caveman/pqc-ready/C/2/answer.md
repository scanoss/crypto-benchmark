**The repository is not ready for post-quantum cryptography.** Every public-key use in its Go code is quantum-vulnerable (RSA, ECDSA P-256, or TLS with ECDHE and RSA/ECDSA certificates). I found no post-quantum algorithm anywhere. I worked only from the scanner inventory and did not open the source files myself.

**Production code on the live path.** Reachable from `caveman-proxy`'s `runServe`:
- `proxy/internal/identity/oidc.go:178` parses an ECDSA P-256 public key from an OIDC identity-provider key set.
- `proxy/internal/identity/tls.go:63` loads the server certificate and key pair.
- `proxy/internal/identity/tls.go:113` parses the client CA certificate.
- `shared/platform/cabundle/cabundle.go:67` parses root CA certificates.
- `proxy/internal/identity/tls.go:51` and `:68` set the server TLS configuration with a TLS 1.2 minimum.
- `proxy/internal/identity/tls.go:71-73` pins ECDHE-ECDSA and ECDHE-RSA cipher suites. These are key exchange and authentication that a quantum computer breaks. Each line pairs an ECDSA suite with an RSA suite.
- `proxy/cmd/caveman-proxy/main.go:370` wraps the listener in TLS.
- `proxy/internal/standalone/standalone.go:588` sets the TLS client configuration.

**Production code that the scanner marks unreachable.**
- `proxy/internal/identity/oidc.go:249` verifies RSA PKCS#1 v1.5 with SHA-256.
- `proxy/internal/identity/oidc.go:252` verifies ECDSA.
- `proxy/internal/identity/tls.go:142` verifies the client certificate chain. The scanner also lists `tls.go:138` (the `x509.VerifyOptions` setup) as unreachable.

These are probably the OIDC token-signature checks and the client-certificate check. The scanner could not trace a call path to them, so check whether they really run.

**Test code only.** Go tests generate and use RSA and ECDSA P-256 keys and certificates. They are in `oidc_test.go`, `tls_test.go`, `principal_sources_test.go`, `config_test.go` and `cabundle_test.go`. A fix has to cover these too, or the tests will break. In `oidc_test.go`, line 259 also generates a 1024-bit RSA key, which is weak even before quantum attacks.

**Not counted.** The inventory also lists Node `.mjs` and Python files that use Ed25519, ECDSA P-256 and signature verification. They are outside this Go-only scope, so I left them out. Migrating the whole repository would need them too.

```json
{"claims": [
{"component":"","file":"proxy/internal/identity/oidc.go","lines":[178,178],"algorithm":"ECDSA","what":"key","verdict":""},
{"component":"","file":"proxy/internal/identity/oidc.go","lines":[249,249],"algorithm":"RSA","what":"signature","verdict":""},
{"component":"","file":"proxy/internal/identity/oidc.go","lines":[252,252],"algorithm":"ECDSA","what":"signature","verdict":""},
{"component":"","file":"proxy/cmd/caveman-proxy/main.go","lines":[370,370],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[51,51],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[63,63],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[68,68],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[71,73],"algorithm":"ECDH","what":"key-exchange","verdict":""},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[113,113],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"proxy/internal/identity/tls.go","lines":[142,142],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"proxy/internal/standalone/standalone.go","lines":[588,588],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"shared/platform/cabundle/cabundle.go","lines":[67,67],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"proxy/internal/config/config_test.go","lines":[715,715],"algorithm":"ECDSA","what":"key-generation","verdict":""},
{"component":"","file":"proxy/internal/config/config_test.go","lines":[720,720],"algorithm":"unknown","what":"certificate","verdict":""},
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
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[42,42],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[46,46],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[53,53],"algorithm":"ECDSA","what":"key-generation","verdict":""},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[56,56],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[60,60],"algorithm":"ECDSA","what":"key","verdict":""},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[329,329],"algorithm":"ECDSA","what":"key-generation","verdict":""},
{"component":"","file":"proxy/internal/identity/tls_test.go","lines":[332,332],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[46,46],"algorithm":"ECDSA","what":"key-generation","verdict":""},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[49,49],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[52,52],"algorithm":"ECDSA","what":"key-generation","verdict":""},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[53,54],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[59,59],"algorithm":"ECDSA","what":"key","verdict":""},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[71,71],"algorithm":"ECDSA","what":"key-generation","verdict":""},
{"component":"","file":"proxy/internal/standalone/principal_sources_test.go","lines":[81,81],"algorithm":"ECDSA","what":"signature","verdict":""},
{"component":"","file":"shared/platform/cabundle/cabundle_test.go","lines":[19,19],"algorithm":"ECDSA","what":"key-generation","verdict":""},
{"component":"","file":"shared/platform/cabundle/cabundle_test.go","lines":[24,24],"algorithm":"unknown","what":"certificate","verdict":""}
]}
```