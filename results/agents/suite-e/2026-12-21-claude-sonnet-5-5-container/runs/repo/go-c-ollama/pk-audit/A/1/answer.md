The repository uses no key exchange. Its public-key cryptography is Ed25519 and SSH-key signing for request authentication, plus one X.509 certificate parse. Every public-key use is flagged, because none is P-384, RSA-3072, ML-KEM or ML-DSA. I made no changes.

**Inventory**
- **Key generation:** `cmd/cmd.go:2299` generates an Ed25519 key. Lines 2304 (`ssh.MarshalPrivateKey`), 2317 (`ssh.NewPublicKey`) and 2322 (`ssh.MarshalAuthorizedKey`) serialize it into the `~/.ollama/id_ed25519` key pair.
- **Signing:** `auth/auth.go:78` signs with `privateKey.Sign`. The key comes from a file parsed with `ssh.ParsePrivateKey` (lines 34 and 66). The algorithm is therefore set by the file, not the code, and I marked these as `unknown`. The default key is Ed25519. `auth.Sign` is called by `api/client.go`, `server/cloud_proxy.go`, `server/auth.go`, `app/tools/web_search.go`, `app/tools/web_fetch.go`, `app/updater/updater.go`, `app/ui/ui.go` and `anthropic/anthropic.go`.
- **Public-key derivation:** `auth/auth.go:39` and `:72` marshal the public key with `ssh.MarshalAuthorizedKey`. They are also `unknown`.
- **Test code:** `server/model_recommendations_test.go` generates an Ed25519 key (628), marshals it (632), parses a public key (655) and verifies a signature (664).
- **Certificates:** `app/updater/updater_windows.go:324` calls `x509.ParseCertificate`. The key algorithm depends on the certificate, so I marked it `unknown`.
- **Not reported:**
  - `transfer/redirect_test.go` only builds a cert pool and a TLS config, so I did not count it as a use.
  - SHA-256 and MD5 are hashes, not public-key algorithms, so they are outside the flagging rule and not in the claims.

**Plan (nothing changed yet)**
1. Replace Ed25519 key generation in `cmd/cmd.go` with ML-DSA. This needs a Go ML-DSA implementation, and I did not check which one is available.
2. Switch `auth.Sign` to ML-DSA, or to P-384 ECDSA as an interim step. Check that the server side that verifies the `<pubkey>:<signature>` header can accept the new key type.
3. Migrate the existing key files on users' machines, or support both key types during a transition.
4. Update the test helper in `server/model_recommendations_test.go` to match.
5. Review which key algorithms the certificates parsed in `updater_windows.go` use, and require P-384, RSA-3072 or ML-DSA.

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
{"component": "", "file": "app/updater/updater_windows.go", "lines": [324, 324], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [628, 628], "algorithm": "Ed25519", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [632, 632], "algorithm": "Ed25519", "what": "key", "verdict": "flagged"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [655, 655], "algorithm": "unknown", "what": "key", "verdict": "flagged"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [664, 664], "algorithm": "unknown", "what": "signature", "verdict": "flagged"}
]}
```