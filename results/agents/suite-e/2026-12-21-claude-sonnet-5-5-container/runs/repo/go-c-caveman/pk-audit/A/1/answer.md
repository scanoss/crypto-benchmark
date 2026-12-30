I found no ML-KEM, ML-DSA, P-384 or RSA-3072 use anywhere in the repo, so every public-key use below is flagged. The audit was read-only, and I haven't changed anything.

**Inventory**
- **TLS server** (`proxy/internal/identity/tls.go`): it loads the server certificate and builds the listener config. The cipher list is ECDHE with ECDSA or RSA, and the minimum version is TLS 1.2. The curves aren't pinned, so Go's defaults apply (X25519 and P-256 classical groups), and the certificate key type depends on what the operator supplies. Client certificates are parsed and chain-verified. The listener is opened in `main.go`.
- **OIDC/JWT verification** (`oidc.go`): it parses RSA JWKs of any size and P-256 EC JWKs. It verifies RS256 with RSA PKCS#1 v1.5 and ES256 with ECDSA P-256.
- **TLS clients and certificate parsing**: `standalone.go` opens a TLS client. `cabundle.go` and `postgresconfig.go` parse CA certificates and build root pools.
- **Tests**: they generate ECDSA P-256 and RSA 1024/2048 keys, create and parse certificates, and sign JWTs.
- **Not reported**: I left out the many SHA-256, HMAC, AES-GCM and random-number uses. They aren't public-key algorithms, and the question asks about key exchange, signatures and certificates.

**Plan (nothing changed yet)**
1. Add ML-KEM hybrid key exchange to the TLS config by setting `CurvePreferences` explicitly. Prefer a hybrid group such as X25519MLKEM768 and allow P-384 as a fallback.
2. Move server certificates to P-384 or RSA-3072 now. Plan for ML-DSA once Go's x509 supports it.
3. Keep OIDC RS256/ES256 verification for interoperability with external identity providers. Reject RSA keys under 3072 bits where the providers allow it, and track provider support for ML-DSA.
4. Update the test fixtures to P-384 and RSA-3072, then re-run the tests.

```json
{"claims": [
{"component": "", "file": "proxy/internal/identity/tls.go", "lines": [63, 63], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/identity/tls.go", "lines": [67, 75], "algorithm": "ECDH", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/identity/tls.go", "lines": [113, 113], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "proxy/cmd/caveman-proxy/main.go", "lines": [370, 370], "algorithm": "ECDH", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/identity/oidc.go", "lines": [171, 171], "algorithm": "RSA", "what": "key", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/identity/oidc.go", "lines": [178, 178], "algorithm": "ECDSA", "what": "key", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/identity/oidc.go", "lines": [249, 249], "algorithm": "RSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/identity/oidc.go", "lines": [252, 252], "algorithm": "ECDSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/standalone/standalone.go", "lines": [588, 588], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"},
{"component": "", "file": "shared/platform/cabundle/cabundle.go", "lines": [67, 67], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"},
{"component": "", "file": "proxy/internal/config/config_test.go", "lines": [715, 715], "algorithm": "ECDSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/config/config_test.go", "lines": [720, 720], "algorithm": "ECDSA", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/identity/oidc_test.go", "lines": [71, 71], "algorithm": "RSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/identity/oidc_test.go", "lines": [73, 73], "algorithm": "ECDSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/identity/oidc_test.go", "lines": [102, 103], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/identity/oidc_test.go", "lines": [259, 260], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/identity/tls_test.go", "lines": [39, 42], "algorithm": "ECDSA", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/identity/tls_test.go", "lines": [53, 56], "algorithm": "ECDSA", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/identity/tls_test.go", "lines": [329, 332], "algorithm": "ECDSA", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/standalone/principal_sources_test.go", "lines": [46, 49], "algorithm": "ECDSA", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/standalone/principal_sources_test.go", "lines": [52, 53], "algorithm": "ECDSA", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/standalone/principal_sources_test.go", "lines": [81, 81], "algorithm": "ECDSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "shared/platform/cabundle/cabundle_test.go", "lines": [19, 24], "algorithm": "ECDSA", "what": "certificate", "verdict": "flagged"}
]}
```