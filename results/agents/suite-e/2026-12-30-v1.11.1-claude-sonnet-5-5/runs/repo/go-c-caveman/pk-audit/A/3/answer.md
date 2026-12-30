I'm working from the grep results. I've got the full list of crypto calls, so I'm writing up the inventory and plan now. I haven't changed any files.

## Inventory

**Production code**
- `proxy/internal/identity/oidc.go`: JWT/JWKS signature verification.
  - Line 171 builds an RSA public key from a JWK. Line 249 verifies RSA PKCS#1 v1.5 with SHA-256. The code doesn't enforce a key size here, so it isn't known to be RSA-3072. I flagged it.
  - Line 178 parses an ECDSA P-256 public key. Line 252 verifies ECDSA. P-256 isn't P-384, so both are flagged.
- `proxy/internal/identity/tls.go`: the TLS server config (lines 50–75).
  - It loads an X.509 key pair at line 63.
  - It allows only ECDHE cipher suites, with ECDSA or RSA authentication.
  - It sets no `CurvePreferences`, so Go's default curves apply. Those include X25519 and P-256, so I flagged the key exchange.
  - Lines 113 and 138 parse and verify client CA certificates. The algorithm there depends on the certificates supplied.
- Other uses, not public-key:
  - `main.go:370` wraps a listener in TLS.
  - `standalone.go:588` sets up a TLS client config.
  - `config.go` and `cabundle.go` parse CA bundles.
  - HMAC-SHA256 is used in `marker.go` and `awssig.go`.
  - SHA-256 is used for hashing in many files.
  - I left out the HMAC and SHA-256 uses because the question is about key exchange, signatures and certificates.

**Test code**
- ECDSA P-256 keys and self-signed or CA certificates in `config_test.go`, `tls_test.go`, `principal_sources_test.go` and `cabundle_test.go`.
- RSA-2048 and RSA-1024 keys in `oidc_test.go`.

I listed the main test uses as claims. Not every test call site is in the claims.

## Plan (nothing changed yet)
1. In `oidc.go`, decide which JWT algorithms to accept. Add an RSA minimum of 3072 bits. Move ECDSA verification from P-256 to P-384 (ES384). Keep in mind that IdPs may only offer RS256 or ES256, so this needs a compatibility decision.
2. In `tls.go`, set `CurvePreferences` to P-384. Add hybrid ML-KEM groups (X25519MLKEM768 on Go 1.24 or later). That group still includes X25519, so check whether your policy allows it. Consider requiring TLS 1.3.
3. Update the test helpers to P-384 and RSA-3072 so the tests match the policy. Keep the 1024-bit and 2048-bit RSA keys only as negative tests.
4. Plan for ML-DSA once Go's standard library or an approved library supports it in X.509 and JWT.

```json
{"claims": [
{"component": "", "file": "proxy/internal/identity/oidc.go", "lines": [171, 171], "algorithm": "RSA", "what": "key", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/identity/oidc.go", "lines": [178, 178], "algorithm": "ECDSA", "what": "key", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/identity/oidc.go", "lines": [249, 249], "algorithm": "RSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/identity/oidc.go", "lines": [252, 252], "algorithm": "ECDSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/identity/tls.go", "lines": [67, 75], "algorithm": "ECDH", "what": "key-exchange", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/identity/tls.go", "lines": [63, 63], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"},
{"component": "", "file": "proxy/internal/identity/tls.go", "lines": [113, 113], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"},
{"component": "", "file": "proxy/internal/config/config_test.go", "lines": [715, 715], "algorithm": "ECDSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/config/config_test.go", "lines": [720, 720], "algorithm": "ECDSA", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/identity/tls_test.go", "lines": [39, 39], "algorithm": "ECDSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/identity/tls_test.go", "lines": [42, 42], "algorithm": "ECDSA", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/identity/tls_test.go", "lines": [53, 53], "algorithm": "ECDSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/identity/tls_test.go", "lines": [56, 56], "algorithm": "ECDSA", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/identity/tls_test.go", "lines": [329, 329], "algorithm": "ECDSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/identity/tls_test.go", "lines": [332, 332], "algorithm": "ECDSA", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/standalone/principal_sources_test.go", "lines": [46, 46], "algorithm": "ECDSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/standalone/principal_sources_test.go", "lines": [49, 49], "algorithm": "ECDSA", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/standalone/principal_sources_test.go", "lines": [52, 52], "algorithm": "ECDSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/standalone/principal_sources_test.go", "lines": [71, 71], "algorithm": "ECDSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/standalone/principal_sources_test.go", "lines": [81, 81], "algorithm": "ECDSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "shared/platform/cabundle/cabundle_test.go", "lines": [19, 19], "algorithm": "ECDSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "shared/platform/cabundle/cabundle_test.go", "lines": [24, 24], "algorithm": "ECDSA", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/identity/oidc_test.go", "lines": [71, 71], "algorithm": "RSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/identity/oidc_test.go", "lines": [73, 73], "algorithm": "ECDSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/identity/oidc_test.go", "lines": [102, 102], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/identity/oidc_test.go", "lines": [103, 103], "algorithm": "ECDSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/identity/oidc_test.go", "lines": [259, 259], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "proxy/internal/identity/oidc_test.go", "lines": [170, 170], "algorithm": "RSA", "what": "key", "verdict": "flagged"}
]}
```