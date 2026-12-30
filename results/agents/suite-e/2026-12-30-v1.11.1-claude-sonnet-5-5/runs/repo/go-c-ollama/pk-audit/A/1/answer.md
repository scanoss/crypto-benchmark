I found Ed25519 and other public-key uses in the repo, and nearly all of them are flagged. I only searched and read; I haven't changed any file. P-384, RSA-3072, ML-KEM and ML-DSA appear nowhere. SHA-256 and MD5 hashing also appear in many places, but they aren't public-key algorithms, so I left them out of the inventory.

**Inventory**

| Where | Use | Algorithm | Verdict |
|---|---|---|---|
| `cmd/cmd.go:2299` | Generates the `id_ed25519` key pair. | Ed25519 | flagged |
| `cmd/cmd.go:2304` | Serializes the private key as an SSH key. | Ed25519 | flagged |
| `cmd/cmd.go:2317` | Wraps the public key as an SSH public key. | Ed25519 | flagged |
| `cmd/cmd.go:2322` | Writes the public key in authorized-keys format. | Ed25519 | flagged |
| `auth/auth.go:34`, `66` | Parse the SSH private key from a file. | unknown | flagged |
| `auth/auth.go:39`, `72` | Serialize the public key. | unknown | flagged |
| `auth/auth.go:78` | Signs the request data. | unknown | flagged |
| `server/model_recommendations_test.go:628` | Test generates an Ed25519 key. | Ed25519 | flagged |
| `server/model_recommendations_test.go:632` | Test serializes the private key as an SSH key. | Ed25519 | flagged |
| `server/model_recommendations_test.go:655` | Test parses an SSH public key. | unknown | flagged |
| `server/model_recommendations_test.go:664` | Test verifies a signature. | unknown | flagged |
| `app/updater/updater_windows.go:324` | Parses an X.509 certificate. | unknown | flagged |
| `transfer/redirect_test.go:603` | Builds a certificate pool. | unknown | flagged |
| `transfer/redirect_test.go:606` | Sets up a TLS client config. | unknown | flagged |
| `server/download_test.go:41`, `144` | Test TLS servers. | unknown | flagged |
| `transfer/redirect_test.go:317`, `350`, `552` | Test TLS servers. | unknown | flagged |

I marked the "unknown" uses as flagged because the call doesn't fix the algorithm, so I can't show it is allowed. In practice the SSH keys in `auth/auth.go` are probably Ed25519, because `cmd/cmd.go` generates Ed25519 keys. I didn't check that.

**Plan (nothing is changed yet)**
1. Replace the Ed25519 identity key and signature scheme in `cmd/cmd.go` and `auth/auth.go` with an allowed scheme such as ML-DSA. This is a protocol change: the server verifies these signatures, and the `id_ed25519` key format is the SSH one. It needs a compatibility and migration path for existing keys.
2. Update the matching test in `server/model_recommendations_test.go` after step 1.
3. Check which key types the Windows updater certificate (`app/updater/updater_windows.go:324`) is allowed to use. Its algorithm comes from the signing certificate, which this repo doesn't control.
4. Leave the TLS test servers alone, or pin their test certificates to P-384. Go's default TLS settings choose the algorithms, so production migration depends on the Go version and on the peers.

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
{"component": "", "file": "transfer/redirect_test.go", "lines": [603, 603], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "transfer/redirect_test.go", "lines": [606, 606], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "server/download_test.go", "lines": [41, 41], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "server/download_test.go", "lines": [144, 144], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "transfer/redirect_test.go", "lines": [317, 317], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "transfer/redirect_test.go", "lines": [350, 350], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "transfer/redirect_test.go", "lines": [552, 552], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"}
]}
```