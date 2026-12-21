I inventoried the public-key uses: the Ed25519 and SSH key handling, signing and verification, and the x509 and TLS code. I left the SHA-256 and MD5 hash calls out of the claims, because the question is about public-key algorithms. I haven't changed any file.

**Inventory**

| Location | Use | Algorithm | Verdict |
|---|---|---|---|
| `cmd/cmd.go:2299` | Generates the `~/.ollama/id_ed25519` key | Ed25519 | flagged |
| `cmd/cmd.go:2304` | Serializes the private key as an SSH key | Ed25519 | flagged |
| `cmd/cmd.go:2317` | Creates the SSH public key | Ed25519 | flagged |
| `auth/auth.go:34` | Parses the SSH private key | unknown (SSH key type) | flagged |
| `auth/auth.go:66` | Parses the SSH private key | unknown (SSH key type) | flagged |
| `auth/auth.go:78` | Signs data with the SSH key; `auth.Sign` is called from many places (`api/client.go`, `server/auth.go` and others) | unknown (SSH key type) | flagged |
| `server/model_recommendations_test.go:628` | Test generates a key | Ed25519 | flagged |
| `server/model_recommendations_test.go:632` | Test serializes the private key | Ed25519 | flagged |
| `server/model_recommendations_test.go:655` | Test parses a public key | unknown (SSH key type) | flagged |
| `server/model_recommendations_test.go:664` | Test verifies a signature | unknown (SSH key type) | flagged |
| `app/updater/updater_windows.go:324` | Parses an x509 certificate | unknown | flagged |
| `transfer/redirect_test.go:603` | Builds an x509 certificate pool | unknown | flagged |
| `transfer/redirect_test.go:606` | Opens a TLS client config with a root CA pool | unknown | flagged |

I did not report the `auth.Sign` wrapper calls separately. The signing operation itself is at `auth/auth.go:78`.

None of these uses is P-384, RSA-3072, ML-KEM or ML-DSA, so none is "allowed". I flagged the SSH and certificate calls because the call alone doesn't fix an algorithm. I didn't open the key or certificate material to check.

**Plan (nothing changed yet)**
1. Replace Ed25519 key generation in `cmd/cmd.go` with ML-DSA, or with ECDSA P-384 as an interim step. Support reading existing `id_ed25519` keys during the transition.
2. Change `auth/auth.go` and the server-side signature verification together. The signing scheme is the client–server challenge, so both ends must move at once. Version the protocol so old clients keep working for a while.
3. Check which algorithms the certificates in `updater_windows.go` and the TLS config use. Require P-384 or RSA-3072 or larger, with ML-KEM hybrid key exchange where it is available.
4. Update the tests (`model_recommendations_test.go`, `redirect_test.go`) to the new algorithms.

```json
{"claims": [
{"component": "", "file": "cmd/cmd.go", "lines": [2299, 2299], "algorithm": "Ed25519", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "cmd/cmd.go", "lines": [2304, 2304], "algorithm": "Ed25519", "what": "key", "verdict": "flagged"},
{"component": "", "file": "cmd/cmd.go", "lines": [2317, 2317], "algorithm": "Ed25519", "what": "key", "verdict": "flagged"},
{"component": "", "file": "auth/auth.go", "lines": [34, 34], "algorithm": "unknown", "what": "key", "verdict": "flagged"},
{"component": "", "file": "auth/auth.go", "lines": [66, 66], "algorithm": "unknown", "what": "key", "verdict": "flagged"},
{"component": "", "file": "auth/auth.go", "lines": [78, 78], "algorithm": "unknown", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [628, 628], "algorithm": "Ed25519", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [632, 632], "algorithm": "Ed25519", "what": "key", "verdict": "flagged"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [655, 655], "algorithm": "unknown", "what": "key", "verdict": "flagged"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [664, 664], "algorithm": "unknown", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "app/updater/updater_windows.go", "lines": [324, 324], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "transfer/redirect_test.go", "lines": [603, 603], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "transfer/redirect_test.go", "lines": [606, 606], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"}
]}
```