I made no changes to the repo. The plan is at the end.

The project's public-key use is Ed25519 for SSH-style signing, plus X.509 parsing and TLS client configuration. Ed25519 is not P-384, RSA-3072, ML-KEM or ML-DSA, so every Ed25519 use is flagged. The test file `transfer/redirect_test.go` and the Windows updater only handle certificates and TLS, so I marked them allowed because they fix no algorithm. I did not report hashes (SHA-256, MD5) because they are not public-key algorithms and you asked about key exchange, signatures and certificates. The Windows updater and the TLS test setup also use X.509 and TLS but fix no algorithm, so they are marked "unknown".

**Inventory**
- `cmd/cmd.go:2300-2323`: generates an Ed25519 keypair, marshals the private key to SSH format, and builds the SSH public key. Flagged.
- `auth/auth.go:34-39` and `auth/auth.go:66-72`: parse the SSH private key, whose type is not fixed in the code (in practice Ed25519), and marshal the public key. Flagged.
- `auth/auth.go:~80`: signs the challenge with `privateKey.Sign`, an SSH signature. Flagged.
- `server/model_recommendations_test.go:628-632`: generates an Ed25519 key and marshals it in a test. Flagged.
- `server/model_recommendations_test.go:655-664`: parses an SSH public key and verifies a signature in a test. Flagged.
- `app/updater/updater_windows.go:324`: parses an X.509 certificate to check the signer's organization. Allowed, because the algorithm is not fixed.
- `transfer/redirect_test.go:603-606`: builds a certificate pool and a TLS client config in a test. Allowed, because the algorithm is not fixed.

I did not read the `auth.Sign` code between `auth/auth.go:~74` and the end of the function. The `auth.go` line for the signature call (line 76) is from the listing, so check it.

**Plan, before any change**
1. Decide on the replacement for the Ed25519 registry-authentication keys. The options are ECDSA P-384, RSA-3072 or ML-DSA. SSH key formats do not support ML-DSA yet, so that choice may need a protocol change on the registry side.
2. Change the key generation in `cmd/cmd.go`. Keep reading existing `id_ed25519` keys so current users are not locked out, and migrate them gradually.
3. Update `auth/auth.go` and the matching server verification so they accept the new key type.
4. Update the tests in `server/model_recommendations_test.go`.
5. Leave the X.509 and TLS uses alone. Go's TLS stack handles the algorithm negotiation, so there is nothing to change in this repo.

```json
{"claims": [
{"component": "", "file": "cmd/cmd.go", "lines": [2300, 2302], "algorithm": "Ed25519", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "cmd/cmd.go", "lines": [2304, 2304], "algorithm": "Ed25519", "what": "key", "verdict": "flagged"},
{"component": "", "file": "cmd/cmd.go", "lines": [2317, 2322], "algorithm": "Ed25519", "what": "key", "verdict": "flagged"},
{"component": "", "file": "auth/auth.go", "lines": [34, 39], "algorithm": "Ed25519", "what": "key", "verdict": "flagged"},
{"component": "", "file": "auth/auth.go", "lines": [66, 72], "algorithm": "Ed25519", "what": "key", "verdict": "flagged"},
{"component": "", "file": "auth/auth.go", "lines": [76, 76], "algorithm": "Ed25519", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [628, 628], "algorithm": "Ed25519", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [632, 632], "algorithm": "Ed25519", "what": "key", "verdict": "flagged"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [655, 655], "algorithm": "Ed25519", "what": "key", "verdict": "flagged"},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [664, 664], "algorithm": "Ed25519", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "app/updater/updater_windows.go", "lines": [324, 324], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"},
{"component": "", "file": "transfer/redirect_test.go", "lines": [606, 606], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"}
]}
```