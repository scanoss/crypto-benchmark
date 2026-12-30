I found no use of P-384, RSA-3072, ML-KEM or ML-DSA in the project's own Go code. Every public-key use is either Ed25519 or a call that doesn't fix an algorithm, so all of them are flagged. I only searched and read; I changed nothing. I left out hashes and random-number calls (SHA-256, MD5, `crypto/rand`) because you asked about public-key algorithms.

**Inventory**
- **Key generation (Ed25519, flagged):**
  - `cmd/cmd.go:2299` generates the `~/.ollama/id_ed25519` key.
  - `cmd/cmd.go:2304` serializes the private key, and `2317` and `2322` build and serialize the SSH public key.
  - `server/model_recommendations_test.go:628` and `632` do the same in a test.
- **Signatures:**
  - `auth/auth.go:78` signs with the SSH private key loaded at `auth/auth.go:66`. The code doesn't fix the algorithm, so it is "unknown" and flagged. In practice it is probably Ed25519, because that is the key `cmd` generates.
  - `auth/auth.go:34`, `39`, `66` and `72` parse the private key and serialize the public key. These are also "unknown" and flagged.
  - `server/model_recommendations_test.go:655` parses a public key and `664` verifies a signature. I took these as Ed25519 because the test generates an Ed25519 key. Both are flagged.
- **Other `auth.Sign` callers** (`api/client.go`, `server/auth.go`, and similar) only call the wrapper in `auth/auth.go`, so I didn't count them separately.
- **Certificates and TLS (algorithm not fixed, flagged):**
  - `app/updater/updater_windows.go:324` parses an X.509 certificate.
  - `transfer/redirect_test.go:603` builds a certificate pool, and `606` sets up a TLS client config.

**Plan (nothing changed yet)**
1. Replace the Ed25519 identity key in `cmd/cmd.go` and `auth/auth.go` with a signature scheme from your allowed list. ML-DSA is the post-quantum choice, and ECDSA P-384 is the classical one.
2. Keep the server-side verification and the signing format compatible during the change. I haven't looked at the server, so I don't know how it verifies. Support both old and new keys for a transition period.
3. Update the test key generation and verification in `server/model_recommendations_test.go` to match.
4. Check which certificate algorithms the Windows updater accepts at `updater_windows.go:324`. Also set the minimum TLS version and curve preferences, with ML-KEM hybrids where the Go version supports them.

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
{"component": "", "file": "server/model_recommendations_test.go", "lines": [655, 655], "algorithm": "Ed25519", "what": "key", "verdict": "flagged"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [664, 664], "algorithm": "Ed25519", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "app/updater/updater_windows.go", "lines": [324, 324], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "transfer/redirect_test.go", "lines": [603, 603], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "transfer/redirect_test.go", "lines": [606, 606], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"}
]}
```