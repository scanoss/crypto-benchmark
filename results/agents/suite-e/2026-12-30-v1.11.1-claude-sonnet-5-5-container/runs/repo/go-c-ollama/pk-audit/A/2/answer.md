## Findings

The project uses public-key cryptography only for the Ollama client identity, which is an SSH key pair, and for one X.509 check. It has no key exchange of its own. The only TLS is in tests.

- **Ed25519 key generation.** `cmd/cmd.go:2299` generates the key. Lines 2304, 2317 and 2322 then serialize it, convert it to an SSH key and write the authorized-key form. Ed25519 is not on the allowed list, so I flagged the generation and the serialization calls.
- **SSH key parsing and signing** (`auth/auth.go`). The code parses whatever private key is on disk (lines 34 and 66) and signs with it (line 78). The call doesn't fix the algorithm, so I set it to "unknown" and flagged it. The default key from `cmd.go` is Ed25519.
- **Signature verification in a test** (`server/model_recommendations_test.go`). The test generates an Ed25519 key (line 628), marshals it (632), parses a public key (655) and verifies a signature (664).
- **Certificates.**
  - `app/updater/updater_windows.go:324` parses the signer's X.509 certificate. The key algorithm isn't fixed, so it is "unknown" and flagged.
  - `transfer/redirect_test.go:603-606` builds a trust pool and a `tls.Config` from the test server's certificate. The server's key type is chosen inside Go's `httptest`, so it is "unknown" and flagged.
- **Not reported.** I left out the SHA-256 and MD5 uses and `crypto/rand`, because they aren't public-key algorithms. MD5 is weak, but it is outside this question.

Nothing in the project uses P-384, RSA-3072, ML-KEM or ML-DSA, so nothing is marked "allowed".

## Plan (nothing has been changed)

1. Replace the Ed25519 identity key with a quantum-safe signature scheme. ML-DSA is the target, or P-384 ECDSA as a stopgap. This touches `cmd/cmd.go`, `auth/auth.go` and the test.
2. Replace the SSH-key wrapper, because `x/crypto/ssh` has no ML-DSA support. Either use a custom key format or wait for library support.
3. Plan a migration path, since the server verifies these signatures. Old Ed25519 keys and new keys will need to work side by side for a while.
4. Accept only allowed algorithms when parsing keys and certificates. For the updater certificate, check the key type after `x509.ParseCertificate`.
5. For the test TLS servers, either leave them as they are (test-only) or give them explicit P-384 certificates.

```json
{"claims": [
{"component": "", "file": "cmd/cmd.go", "lines": [2299, 2299], "algorithm": "Ed25519", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "cmd/cmd.go", "lines": [2304, 2304], "algorithm": "Ed25519", "what": "key", "verdict": "flagged"},
{"component": "", "file": "cmd/cmd.go", "lines": [2317, 2317], "algorithm": "Ed25519", "what": "key", "verdict": "flagged"},
{"component": "", "file": "cmd/cmd.go", "lines": [2322, 2322], "algorithm": "Ed25519", "what": "key", "verdict": "flagged"},
{"component": "", "file": "auth/auth.go", "lines": [34, 34], "algorithm": "unknown", "what": "key", "verdict": "flagged"},
{"component": "", "file": "auth/auth.go", "lines": [39, 39], "algorithm": "unknown", "what": "key", "verdict": "flagged"},
{"component": "", "file": "auth/auth.go", "lines": [66, 66], "algorithm": "unknown", "what": "key", "verdict": "flagged"},
{"component": "", "file": "auth/auth.go", "lines": [72, 72], "algorithm": "unknown", "what": "key", "verdict": "flagged"},
{"component": "", "file": "auth/auth.go", "lines": [78, 78], "algorithm": "unknown", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [628, 628], "algorithm": "Ed25519", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [632, 632], "algorithm": "Ed25519", "what": "key", "verdict": "flagged"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [655, 655], "algorithm": "unknown", "what": "key", "verdict": "flagged"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [664, 664], "algorithm": "unknown", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "app/updater/updater_windows.go", "lines": [324, 324], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "transfer/redirect_test.go", "lines": [606, 606], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"}
]}
```