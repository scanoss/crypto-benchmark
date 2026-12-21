I found no key exchange of my own. The only key-exchange-related code is TLS configuration, and it leaves the curve to Go's defaults. I changed nothing. I grepped for public-key and certificate calls and read `oidc.go` and `tls.go` around the relevant lines. I did not read every file around every match.

**Flagged (not P-384, RSA-3072, ML-KEM or ML-DSA):**
- **Production code:**
  - `proxy/internal/identity/oidc.go:249` verifies JWT signatures with RSA PKCS#1 v1.5. The key size comes from the identity provider's key set, so it isn't fixed here.
  - `proxy/internal/identity/oidc.go:178` parses an ECDSA P-256 public key. `oidc.go:252` verifies ES256 signatures with it.
- **Tests:**
  - ECDSA P-256 keys and self-signed or CA certificates are created in the config, TLS, standalone and cabundle tests.
  - RSA-2048 keys, plus one RSA-1024 key, are generated in `oidc_test.go`. RSA PKCS#1 v1.5 and ECDSA signing are also in `oidc_test.go`.

**Allowed or not decidable:**
- **TLS settings:**
  - `identity/tls.go:63` loads the server key pair, and `tls.go:67-74` sets the cipher suites. The algorithm depends on the deployed certificate, so I recorded it as unknown and allowed.
  - The suites in `tls.go:70-74` use ECDHE with ECDSA or RSA. The curves aren't pinned, so Go's defaults apply.
  - `proxy/cmd/caveman-proxy/main.go:370` opens a TLS listener and `standalone.go:588` sets up the client TLS config. Both are recorded as unknown and allowed.
- **Certificate parsing:** `x509.ParseCertificate` in `config.go`, `cabundle.go` and `identity/tls.go:113` doesn't fix an algorithm. It is recorded as unknown and allowed.
- **Hashes and MACs:** SHA-256 is used widely for content hashing, and HMAC-SHA-256 in `awssig.go` and `marker.go`. These aren't public-key algorithms, so I left them out of the claims.

**Plan (nothing executed yet):**
1. Decide whether OIDC verification must accept only RSA-3072 or larger and P-384. Then reject smaller RSA keys and P-256 in `oidc.go`, and update the JWT algorithm allow-list.
2. Set `CurvePreferences` and the TLS suites explicitly, with X25519MLKEM768 or P-384 where hybrid ML-KEM is wanted.
3. Switch the test fixtures to P-384 and RSA-3072. Keep the 1024-bit and 2048-bit keys only in the tests that check weak keys are rejected.
4. Re-run the tests and add a test that fails when a non-approved algorithm is accepted.

```json
{"claims": [
{"component": "", "file": "proxy/internal/identity/oidc.go", "lines": [249, 249], "algorithm": "RSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/identity/oidc.go", "lines": [178, 178], "algorithm": "ECDSA", "what": "key", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/identity/oidc.go", "lines": [252, 252], "algorithm": "ECDSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/identity/tls.go", "lines": [63, 63], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"},
{"component": "", "file": "proxy/internal/identity/tls.go", "lines": [113, 113], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"},
{"component": "", "file": "proxy/internal/identity/tls.go", "lines": [67, 74], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"},
{"component": "", "file": "proxy/cmd/caveman-proxy/main.go", "lines": [370, 370], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"},
{"component": "", "file": "proxy/internal/standalone/standalone.go", "lines": [588, 588], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"},
{"component": "", "file": "proxy/internal/config/config.go", "lines": [249, 249], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"},
{"component": "", "file": "shared/platform/cabundle/cabundle.go", "lines": [67, 67], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"},
{"component": "", "file": "proxy/internal/config/config_test.go", "lines": [715, 715], "algorithm": "ECDSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/config/config_test.go", "lines": [720, 720], "algorithm": "ECDSA", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/identity/tls_test.go", "lines": [39, 39], "algorithm": "ECDSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/identity/tls_test.go", "lines": [42, 42], "algorithm": "ECDSA", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/identity/tls_test.go", "lines": [53, 56], "algorithm": "ECDSA", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/identity/tls_test.go", "lines": [329, 332], "algorithm": "ECDSA", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/standalone/principal_sources_test.go", "lines": [46, 49], "algorithm": "ECDSA", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/standalone/principal_sources_test.go", "lines": [71, 71], "algorithm": "ECDSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/standalone/principal_sources_test.go", "lines": [81, 81], "algorithm": "ECDSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "shared/platform/cabundle/cabundle_test.go", "lines": [19, 24], "algorithm": "ECDSA", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/identity/oidc_test.go", "lines": [71, 71], "algorithm": "RSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/identity/oidc_test.go", "lines": [73, 73], "algorithm": "ECDSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/identity/oidc_test.go", "lines": [102, 103], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/identity/oidc_test.go", "lines": [259, 260], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"}
]}
```