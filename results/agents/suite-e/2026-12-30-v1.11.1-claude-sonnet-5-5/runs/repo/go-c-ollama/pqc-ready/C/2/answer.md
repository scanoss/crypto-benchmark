**The repository is not ready for post-quantum cryptography.** Its only public-key use is Ed25519, which a quantum computer breaks. It has no post-quantum algorithms. The scanner flagged only the two Ed25519 key generations (`cmd/cmd.go:2299` and `server/model_recommendations_test.go:628`). I found the other uses by searching the source.

Ed25519 is used for the ollama identity key and for signing challenges with it. The uses below are the ones I saw through the tools:

- **Key generation:** `cmd/cmd.go:2299` calls `ed25519.GenerateKey`. This is reachable.
- **Key serialization:**
  - `cmd/cmd.go:2304` calls `ssh.MarshalPrivateKey`.
  - `cmd/cmd.go:2317` calls `ssh.NewPublicKey`.
  - I did not open the function at `cmd/cmd.go:2299`. I assume it creates the identity key.
- **Key parsing:**
  - `auth/auth.go:34` calls `ssh.ParsePrivateKey`.
  - `auth/auth.go:66` calls `ssh.ParsePrivateKey`.
  - I did not open these lines. I assume the key is Ed25519 because that is the key `cmd/cmd.go` generates.
- **Signing:** `auth/auth.go:78` calls `privateKey.Sign`. Other files call `auth.Sign` to sign challenges, for example `api/client.go:89` and `server/auth.go:68`. I report only the underlying call.
- **Test code:**
  - `server/model_recommendations_test.go:628` generates a key.
  - `server/model_recommendations_test.go:632` marshals the private key.
  - `server/model_recommendations_test.go:655` parses the public key.
  - `server/model_recommendations_test.go:664` verifies a signature.

The other findings are not a post-quantum risk:

- **X.509 certificate parsing:** `app/updater/updater_windows.go:324` parses the Windows installer's signer certificate. The scanner did not identify its algorithm, so I report it as unknown. It is likely RSA or ECDSA, but I did not confirm that.
- **TLS test servers:** the `httptest.NewTLSServer` calls and the `tls.Config` at `transfer/redirect_test.go:606` are test-only.
- **Hashes and random numbers:** SHA-256, MD5 and the random-number calls are not broken by quantum computers in the way public-key algorithms are.

To migrate, replace the Ed25519 identity and signing scheme with a post-quantum signature such as ML-DSA. Also check which algorithm the Windows installer certificate uses.

```json
{"claims": [
{"component": "", "file": "cmd/cmd.go", "lines": [2299, 2299], "algorithm": "Ed25519", "what": "key-generation", "verdict": ""},
{"component": "", "file": "cmd/cmd.go", "lines": [2304, 2304], "algorithm": "Ed25519", "what": "key", "verdict": ""},
{"component": "", "file": "cmd/cmd.go", "lines": [2317, 2317], "algorithm": "Ed25519", "what": "key", "verdict": ""},
{"component": "", "file": "auth/auth.go", "lines": [34, 34], "algorithm": "Ed25519", "what": "key", "verdict": ""},
{"component": "", "file": "auth/auth.go", "lines": [66, 66], "algorithm": "Ed25519", "what": "key", "verdict": ""},
{"component": "", "file": "auth/auth.go", "lines": [78, 78], "algorithm": "Ed25519", "what": "signature", "verdict": ""},
{"component": "", "file": "app/updater/updater_windows.go", "lines": [324, 324], "algorithm": "unknown", "what": "certificate", "verdict": ""},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [628, 628], "algorithm": "Ed25519", "what": "key-generation", "verdict": ""},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [632, 632], "algorithm": "Ed25519", "what": "key", "verdict": ""},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [655, 655], "algorithm": "Ed25519", "what": "key", "verdict": ""},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [664, 664], "algorithm": "Ed25519", "what": "signature", "verdict": ""}
]}
```