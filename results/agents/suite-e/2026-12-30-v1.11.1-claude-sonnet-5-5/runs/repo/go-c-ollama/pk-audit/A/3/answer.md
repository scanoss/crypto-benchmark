Ed25519 is the only public-key algorithm I found, and it isn't one of the four allowed ones, so every Ed25519 use is flagged. I read the code only and changed nothing.

**Inventory**
- **Key generation:** `cmd/cmd.go:2299` creates an Ed25519 key pair. Lines 2304, 2317 and 2322 then serialize it as an SSH private key, an SSH public key and an authorized-keys line.
- **Key parsing:** `auth/auth.go:34` and `:66` parse the private key, and `:39` and `:72` marshal its public key. The key type is read from the file, so the algorithm is "unknown". In practice it is the Ed25519 key that `cmd.go` generates.
- **Signing:** `auth/auth.go:78` signs a challenge with that key. Many callers use it to authenticate requests: `api/client.go`, `server/auth.go`, `server/cloud_proxy.go`, the web search and fetch tools, the updater and the UI. I counted only the call that actually signs.
- **Test code:** `server/model_recommendations_test.go` generates an Ed25519 key (`:628`), marshals it (`:632`), parses a public key (`:655`) and verifies a signature (`:664`).
- **Certificates and TLS:** these appear only in test and Windows code. `transfer/redirect_test.go:603-606` builds a certificate pool and a TLS config, and neither fixes an algorithm. `app/updater/updater_windows.go:324` parses an X.509 certificate with an algorithm that isn't fixed. I classed both as "unknown" and allowed. They don't use a named public-key algorithm, and the "flagged" rule is about algorithms.
- **Key exchange:** I found no direct key-exchange call.
- **Hashes:** SHA-256 and MD5 are used widely for digests and upload checksums. They aren't public-key algorithms, so they are outside this audit and I left them out of the claims.

**Plan (nothing changed yet)**
1. Decide the replacement for the Ed25519 identity key. The allowed signature options are ML-DSA, or ECDSA P-384 as a transitional choice. The ollama.com server verifies these signatures, so the server must change at the same time.
2. Change key generation in `cmd/cmd.go` and the key parsing and signing in `auth/auth.go`. Keep the existing `id_ed25519` key working during a transition, and add a signature-format version to the challenge.
3. Update the Ed25519 test in `server/model_recommendations_test.go` to match.
4. Check the TLS configuration. Go's TLS stack already supports hybrid ML-KEM key exchange, so no code change is likely there.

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
{"component": "", "file": "app/updater/updater_windows.go", "lines": [324, 324], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"},
{"component": "", "file": "transfer/redirect_test.go", "lines": [603, 603], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"},
{"component": "", "file": "transfer/redirect_test.go", "lines": [606, 606], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"}
]}
```