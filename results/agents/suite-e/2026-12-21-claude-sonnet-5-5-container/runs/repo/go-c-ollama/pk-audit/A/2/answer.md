I found the public-key uses below. All of them are Ed25519 or a certificate. I changed no files.

**Inventory**

| Location | Use | Algorithm | Verdict |
|---|---|---|---|
| `cmd/cmd.go:2299` | Generates the identity key (`ed25519.GenerateKey`) | Ed25519 | flagged |
| `cmd/cmd.go:2304` | Serializes the private key (`ssh.MarshalPrivateKey`) | Ed25519 | flagged |
| `cmd/cmd.go:2317` | Builds the SSH public key (`ssh.NewPublicKey`) | Ed25519 | flagged |
| `auth/auth.go:34` and `auth/auth.go:66` | Parses the private key (`ssh.ParsePrivateKey`) | unknown | flagged |
| `auth/auth.go:78` | Signs the challenge (`privateKey.Sign`) | Ed25519 | flagged |
| `server/model_recommendations_test.go:628` | Test key generation | Ed25519 | flagged |
| `server/model_recommendations_test.go:632` | Test private key serialization | Ed25519 | flagged |
| `server/model_recommendations_test.go:655` | Test public key parsing | unknown | flagged |
| `server/model_recommendations_test.go:664` | Test signature verification | unknown | flagged |
| `app/updater/updater_windows.go:324` | Parses an X.509 certificate | unknown | flagged |
| `transfer/redirect_test.go:603` | Builds a certificate pool | unknown | flagged |
| `transfer/redirect_test.go:606` | Builds a TLS client config | TLS | flagged |

- **Ed25519 is not on your allowed list.** The allowed list is P-384, RSA-3072, ML-KEM and ML-DSA, so every Ed25519 use is flagged.
- **Key type is not fixed at the call.** For the `unknown` rows, the call does not say which algorithm is in use. I flagged them because I could not show they are allowed.
- **No key exchange of its own.** I saw none in the project source. The only TLS use is the test client config in `transfer/redirect_test.go`.
- **Other `auth.Sign` callers are not claimed.** The callers in `api/client.go`, `server/auth.go` and elsewhere go through `auth/auth.go:78`, so I did not list them again.
- **Hashes are left out.** SHA-256 and MD5 appear in many files, but they are not public-key algorithms, so they are not in the table or the claims block.

**Plan** (nothing changed yet)
1. Replace Ed25519 identity keys with ML-DSA, or with ECDSA P-384 as an interim step. The files are `cmd/cmd.go`, `auth/auth.go` and the server-side verification.
2. Plan a key-format migration. The key path is `~/.ollama/id_ed25519*` and the server expects an SSH-format key. Support both key types during the transition.
3. Check what key type `app/updater/updater_windows.go:324` actually handles, since the call doesn't show it. Require P-384 or RSA-3072 certificates, or ML-DSA ones, once it is known.
4. Update the tests to match: `server/model_recommendations_test.go`, plus the certificate and TLS setup in `transfer/redirect_test.go`.

```json
{"claims": [
{"component": "", "file": "cmd/cmd.go", "lines": [2299, 2299], "algorithm": "Ed25519", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "cmd/cmd.go", "lines": [2304, 2304], "algorithm": "Ed25519", "what": "key", "verdict": "flagged"},
{"component": "", "file": "cmd/cmd.go", "lines": [2317, 2317], "algorithm": "Ed25519", "what": "key", "verdict": "flagged"},
{"component": "", "file": "auth/auth.go", "lines": [34, 34], "algorithm": "unknown", "what": "key", "verdict": "flagged"},
{"component": "", "file": "auth/auth.go", "lines": [66, 66], "algorithm": "unknown", "what": "key", "verdict": "flagged"},
{"component": "", "file": "auth/auth.go", "lines": [78, 78], "algorithm": "Ed25519", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [628, 628], "algorithm": "Ed25519", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [632, 632], "algorithm": "Ed25519", "what": "key", "verdict": "flagged"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [655, 655], "algorithm": "unknown", "what": "key", "verdict": "flagged"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [664, 664], "algorithm": "unknown", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "app/updater/updater_windows.go", "lines": [324, 324], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "transfer/redirect_test.go", "lines": [603, 603], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "transfer/redirect_test.go", "lines": [606, 606], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"}
]}
```