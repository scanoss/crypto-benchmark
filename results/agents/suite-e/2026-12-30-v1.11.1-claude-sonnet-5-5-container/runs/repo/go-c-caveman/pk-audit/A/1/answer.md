I found no ML-KEM or ML-DSA use. I found no P-384 or RSA-3072 use either. Every public-key use I saw is P-256 ECDSA, RSA-2048 or smaller, or a TLS stack that offers ECDHE with ECDSA or RSA. All of these are flagged. I only searched with grep and read no file in full, so line ranges for multi-line calls are approximate.

**Inventory**

- **TLS server** (`proxy/internal/identity/tls.go`):
  - It loads a certificate and key with `tls.LoadX509KeyPair` (line 63).
  - It sets TLS 1.2 as the minimum version, with ECDHE-ECDSA and ECDHE-RSA cipher suites (lines 67–75).
  - The listener is wrapped at `proxy/cmd/caveman-proxy/main.go:370`.
  - The TLS 1.3 key exchange isn't pinned. Go's default would use X25519 or P-256, which isn't an allowed algorithm.
- **TLS client**: `proxy/internal/standalone/standalone.go:588` opens a TLS client context.
- **Certificate parsing** (`tls.go:113`, `cabundle.go:67`): `x509.ParseCertificate` is called on client CA certificates and on the CA bundle. The key algorithm depends on the input, so I recorded it as unknown. I flagged both.
- **JWT/OIDC signature verification** (`oidc.go`):
  - RSA keys (RS256) are parsed at line 171 and verified with PKCS#1 v1.5 at line 249.
  - P-256 ECDSA keys are parsed at line 178 and verified at lines 250–252.
- **Tests** generate P-256 ECDSA keys and certificates, RSA-2048 and RSA-1024 keys, and sign with both. These are in `config_test.go`, `oidc_test.go`, `tls_test.go`, `principal_sources_test.go` and `cabundle_test.go`.
- **Hashing and MACs**: SHA-256, HMAC, AES-GCM in `seal.go`, and random-number use are everywhere. I did not list them as claims, because they aren't public-key algorithms. I also did not claim the other test files that use SHA-256 or `crypto/rand`.

**Plan** (nothing has been changed)

1. Replace the P-256 and RSA verification in `oidc.go` with an allowed algorithm if the identity provider can issue one. If external IdPs force RS256 or ES256, record that as an accepted exception. Go's standard library has no ML-DSA, so a library choice is needed.
2. In the TLS server config, set `CurvePreferences` to P-384 and add ML-KEM hybrids (`X25519MLKEM768` on Go 1.24 and later). Also restrict the cipher suites. Issue server certificates with P-384 or RSA-3072.
3. Change the test fixtures to P-384 and RSA-3072, keeping the 1024-bit key only where a test checks that weak keys are rejected.
4. Re-run the test suite after each step.

```json
{"claims": [
{"component": "", "file": "proxy/internal/identity/tls.go", "lines": [63, 63], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/identity/tls.go", "lines": [67, 75], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/identity/tls.go", "lines": [113, 113], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "proxy/cmd/caveman-proxy/main.go", "lines": [370, 370], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/standalone/standalone.go", "lines": [588, 588], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "shared/platform/cabundle/cabundle.go", "lines": [67, 67], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/identity/oidc.go", "lines": [171, 171], "algorithm": "RSA", "what": "key", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/identity/oidc.go", "lines": [178, 178], "algorithm": "ECDSA", "what": "key", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/identity/oidc.go", "lines": [249, 249], "algorithm": "RSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/identity/oidc.go", "lines": [252, 252], "algorithm": "ECDSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/config/config_test.go", "lines": [715, 715], "algorithm": "ECDSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/config/config_test.go", "lines": [720, 720], "algorithm": "ECDSA", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/identity/oidc_test.go", "lines": [71, 71], "algorithm": "RSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/identity/oidc_test.go", "lines": [73, 73], "algorithm": "ECDSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/identity/oidc_test.go", "lines": [102, 102], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/identity/oidc_test.go", "lines": [103, 103], "algorithm": "ECDSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/identity/oidc_test.go", "lines": [144, 144], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/identity/oidc_test.go", "lines": [145, 145], "algorithm": "ECDSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/identity/oidc_test.go", "lines": [146, 146], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/identity/oidc_test.go", "lines": [214, 214], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/identity/oidc_test.go", "lines": [215, 215], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/identity/oidc_test.go", "lines": [259, 259], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/identity/oidc_test.go", "lines": [260, 260], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/identity/oidc_test.go", "lines": [293, 293], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/identity/oidc_test.go", "lines": [345, 345], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/identity/tls_test.go", "lines": [39, 39], "algorithm": "ECDSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/identity/tls_test.go", "lines": [42, 42], "algorithm": "ECDSA", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/identity/tls_test.go", "lines": [53, 53], "algorithm": "ECDSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/identity/tls_test.go", "lines": [56, 56], "algorithm": "ECDSA", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/identity/tls_test.go", "lines": [329, 329], "algorithm": "ECDSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/identity/tls_test.go", "lines": [332, 332], "algorithm": "ECDSA", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/standalone/principal_sources_test.go", "lines": [46, 46], "algorithm": "ECDSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/standalone/principal_sources_test.go", "lines": [49, 49], "algorithm": "ECDSA", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/standalone/principal_sources_test.go", "lines": [52, 52], "algorithm": "ECDSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/standalone/principal_sources_test.go", "lines": [53, 53], "algorithm": "ECDSA", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/standalone/principal_sources_test.go", "lines": [71, 71], "algorithm": "ECDSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/standalone/principal_sources_test.go", "lines": [81, 81], "algorithm": "ECDSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "shared/platform/cabundle/cabundle_test.go", "lines": [19, 19], "algorithm": "ECDSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "shared/platform/cabundle/cabundle_test.go", "lines": [24, 24], "algorithm": "ECDSA", "what": "certificate", "verdict": "flagged"}
]}
```