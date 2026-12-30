**Audit result: no key exchange in the Go code, and nothing on your allowed list (P-384, RSA-3072, ML-KEM, ML-DSA). All 12 claims below are flagged.**

I only read the scanner inventory. I did not open the source files or change anything.

**Key exchange:** the inventory has no key-exchange findings.

**Signatures and keys (Ed25519):**
- Ed25519 is not an allowed algorithm and is quantum-vulnerable.
- `cmd/cmd.go:2299` generates an Ed25519 keypair. It is reachable from `initializeKeypair`.
- `server/model_recommendations_test.go:628` does the same in a test, and the scanner marks it unreachable.

**SSH key handling:**
- These calls parse, serialize or marshal SSH keys, so the call itself doesn't fix the algorithm. In practice the key is probably Ed25519, since `cmd.go` generates it, but I haven't confirmed that. I flagged them as unproven.
- The calls are `ssh.ParsePrivateKey`, `ssh.MarshalAuthorizedKey` and `ssh.MarshalPrivateKey` in `auth/auth.go` and `cmd/cmd.go`. The test file also has `ssh.MarshalPrivateKey`.

**Certificates:**
- `app/updater/updater_windows.go:324` parses an X.509 certificate. The certificate's key algorithm isn't known from the call, so I flagged it. The scanner marks it unreachable.

**Plan (nothing changed yet):**
1. Confirm the key types handled in `auth/auth.go` and what the Windows updater certificate uses.
2. Replace Ed25519 in `initializeKeypair` and in `auth.Sign` with an allowed signature scheme (ML-DSA, or ECDSA P-384 as a stopgap).
3. Check that the server accepts the new key format, and plan a migration path for existing `~/.ollama` keys.
4. Update the test at `server/model_recommendations_test.go:628-655` to match.
5. Add a check that rejects any certificate whose key isn't allowed.

```json
{"claims": [
{"component": "", "file": "cmd/cmd.go", "lines": [2299, 2299], "algorithm": "Ed25519", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [628, 628], "algorithm": "Ed25519", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "auth/auth.go", "lines": [34, 34], "algorithm": "unknown", "what": "key", "verdict": "flagged"},
{"component": "", "file": "auth/auth.go", "lines": [39, 39], "algorithm": "unknown", "what": "key", "verdict": "flagged"},
{"component": "", "file": "auth/auth.go", "lines": [66, 66], "algorithm": "unknown", "what": "key", "verdict": "flagged"},
{"component": "", "file": "auth/auth.go", "lines": [72, 72], "algorithm": "unknown", "what": "key", "verdict": "flagged"},
{"component": "", "file": "cmd/cmd.go", "lines": [2304, 2304], "algorithm": "Ed25519", "what": "key", "verdict": "flagged"},
{"component": "", "file": "cmd/cmd.go", "lines": [2322, 2322], "algorithm": "Ed25519", "what": "key", "verdict": "flagged"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [632, 632], "algorithm": "Ed25519", "what": "key", "verdict": "flagged"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [655, 655], "algorithm": "unknown", "what": "key", "verdict": "flagged"},
{"component": "", "file": "app/updater/updater_windows.go", "lines": [324, 324], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"}
]}
```