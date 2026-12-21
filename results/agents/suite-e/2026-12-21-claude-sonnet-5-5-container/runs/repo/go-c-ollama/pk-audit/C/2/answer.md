**Findings.** The project's Go code has no key exchange. It has Ed25519 signing and key handling, plus one certificate parse. No algorithm in use is on your allowed list (P-384, RSA-3072, ML-KEM, ML-DSA), so every public-key use below is flagged.

- **Key exchange:** I found no ECDH, X25519, DH or ML-KEM calls. The only TLS use is a test client config at `transfer/redirect_test.go:606`. It sets only `RootCAs`, so it fixes no algorithm and I did not claim it.
- **Signatures:**
  - `cmd/cmd.go:2299` generates an Ed25519 key (flagged).
  - `auth/auth.go:78` signs with `privateKey.Sign`. The key comes from `ssh.ParsePrivateKey`, so its type depends on the key file. The inventory shows Ed25519 generation at `cmd.go:2299`, so I treated it as Ed25519 (flagged).
  - `server/model_recommendations_test.go:628` generates an Ed25519 key in a test (flagged).
- **Key material:** the SSH key parse, marshal and authorized-key calls are Ed25519 keys in practice (flagged). The one exception is `ssh.ParsePublicKey` in the test, where the type is not fixed, so I marked it "unknown" (flagged).
- **Certificate:** `x509.ParseCertificate` at `app/updater/updater_windows.go:324` parses a certificate whose key algorithm is not fixed by the call (flagged as unknown).
- **Not claimed:** SHA-256 and MD5 hashes and CSPRNG calls are not public-key algorithms, so they are out of scope for this question.

**Plan (nothing changed yet):**
1. Replace the Ed25519 identity key generated in `cmd.initializeKeypair` and used in `auth.Sign`. Move to ML-DSA, optionally as a hybrid with the current key during the transition. This depends on the server accepting the new signature format.
2. Keep SSH-format key parsing only as a legacy reader. Add a versioned key format so old keys can still be read.
3. Update the test key generation at `server/model_recommendations_test.go` to match.
4. Check which key algorithm the Windows updater certificate uses. If it is RSA below 3072 bits or ECDSA below P-384, reissue it.
5. Add a test or CI check that flags any new public-key use outside the allowed list.

```json
{"claims": [
{"component": "", "file": "cmd/cmd.go", "lines": [2299, 2299], "algorithm": "Ed25519", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "cmd/cmd.go", "lines": [2304, 2304], "algorithm": "Ed25519", "what": "key", "verdict": "flagged"},
{"component": "", "file": "cmd/cmd.go", "lines": [2322, 2322], "algorithm": "Ed25519", "what": "key", "verdict": "flagged"},
{"component": "", "file": "auth/auth.go", "lines": [34, 34], "algorithm": "Ed25519", "what": "key", "verdict": "flagged"},
{"component": "", "file": "auth/auth.go", "lines": [39, 39], "algorithm": "Ed25519", "what": "key", "verdict": "flagged"},
{"component": "", "file": "auth/auth.go", "lines": [66, 66], "algorithm": "Ed25519", "what": "key", "verdict": "flagged"},
{"component": "", "file": "auth/auth.go", "lines": [72, 72], "algorithm": "Ed25519", "what": "key", "verdict": "flagged"},
{"component": "", "file": "auth/auth.go", "lines": [78, 78], "algorithm": "Ed25519", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [628, 628], "algorithm": "Ed25519", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [632, 632], "algorithm": "Ed25519", "what": "key", "verdict": "flagged"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [655, 655], "algorithm": "unknown", "what": "key", "verdict": "flagged"},
{"component": "", "file": "app/updater/updater_windows.go", "lines": [324, 324], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"}
]}
```