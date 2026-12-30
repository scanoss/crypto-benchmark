I found 22 public-key uses that don't match P-384, RSA-3072, ML-KEM or ML-DSA, so I flagged all of them. I found no P-384, RSA-3072, ML-KEM or ML-DSA use anywhere, so none are "allowed". I changed no files.

**Inventory**

Non-test code:
- **`proxy/internal/identity/oidc.go:178`:** parses an ECDSA P-256 public key from a JWKS set. This is flagged because P-256 isn't P-384.
- **`oidc.go:249`:** verifies RSA PKCS#1 v1.5 with SHA-256 (RS256). It accepts keys of 2048 bits or more, so a 2048-bit key passes. This is flagged because the key size is not pinned to 3072.
- **`oidc.go:252`:** verifies ECDSA P-256 (ES256). This is flagged.

Test code, all flagged. Every key and certificate below is ECDSA P-256 unless the list says RSA:
- **`config_test.go:715` and `:720`:** key generation and certificate creation.
- **`oidc_test.go`:** RSA signing at line 71 and ECDSA signing at line 73. RSA keys are generated at 102, 144, 146, 214, 215, 259 (1024-bit), 260, 293 and 345. EC keys are generated at 103 and 145.
- **`tls_test.go`:** keys at 39, 53 and 329, and certificates at 42, 56 and 332.
- **`principal_sources_test.go`:** keys at 46, 52 and 71, certificates at 49 and 53, and an ECDSA signature at 81.
- **`cabundle_test.go`:** key at 19 and certificate at 24.

**Not claimed**

These calls don't fix an algorithm in the code, so I left them out of the claims:
- Certificate parsing and verification in `identity/tls.go:113` and `:142`, and in `cabundle.go:67`.
- `tls.LoadX509KeyPair` at `tls.go:63`.
- The TLS configurations with a minimum of TLS 1.2 (`tls.go:51`, `tls.go:67` and `standalone.go:588`).

The TLS key exchange comes from Go's defaults, and the certificate algorithms come from whatever files are loaded. I can't tell from the source whether these meet the policy, so check the deployed certificates and curve settings.

The SHA-256, HMAC, AES and random-number uses aren't public-key algorithms, so I left them out of this audit.

**Plan (nothing changed yet)**
1. In `oidc.go`, add P-384 (ES384) support and require RSA keys of 3072 bits or more (RS384), then drop P-256 and a 2048-bit minimum. This depends on what the identity providers actually publish, so confirm that first.
2. Make TLS pin its settings explicitly: curve preferences that include hybrid ML-KEM groups, and P-384 or RSA-3072 certificates.
3. Switch the test fixtures to P-384 and RSA-3072. Keep the 1024-bit and 2048-bit RSA cases only as deliberate negative tests, if they are meant to check rejection of weak keys.
4. Add a CI check that fails when a new `elliptic.P256()` or `rsa.GenerateKey` call with fewer than 3072 bits appears.
5. Track ML-DSA for JWT and certificate signing until Go's standard library and the identity providers support it.

```json
{"claims": [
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