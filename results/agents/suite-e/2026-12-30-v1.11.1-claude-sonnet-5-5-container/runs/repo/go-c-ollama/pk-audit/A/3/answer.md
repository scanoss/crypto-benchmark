This is an inventory only. I changed no files. I searched every `.go` file for crypto calls and counted a use only where I saw the call itself. I left out hashes, MACs and random-number calls (SHA-256, MD5, `rand.Read`), because the question covers key exchange, signatures and certificates. I did not open the files to read the code around each hit, so the line ranges and classifications rest on the search output alone.

**Inventory**
- **Ed25519 key generation and serialization** is in `cmd/cmd.go`. Line 2299 generates the key and line 2304 marshals the private key to SSH format. Lines 2317 and 2322 build the SSH public key and write it in authorized-keys format. Ed25519 is not on the allowed list, so these are flagged.
- **SSH signing and key parsing** is in `auth/auth.go`. Lines 34 and 66 parse a private key from a file, and lines 39 and 72 marshal the public key. Line 78 signs with `privateKey.Sign`. The algorithm depends on the key file, so I record it as unknown and flag it. The default key that `cmd.go` creates is Ed25519.
- **Test code** is in `server/model_recommendations_test.go`. Line 628 generates an Ed25519 key and line 632 marshals it. Line 655 parses an SSH public key and line 664 verifies a signature. All of these are flagged.
- **Certificates and TLS** are in two places. `app/updater/updater_windows.go` line 324 parses an X.509 certificate, and the key algorithm is whatever the certificate carries, so it is unknown and flagged. `transfer/redirect_test.go` line 606 creates a `tls.Config` with a root-CA pool. It fixes no key-exchange or signature algorithm, so it is unknown and flagged.

I found no use of P-384, RSA-3072, ML-KEM or ML-DSA, so no claim is "allowed". Nothing in the project uses RSA, ECDSA, ECDH, X25519 or DH directly.

**Plan (nothing changed yet)**
1. Replace the Ed25519 identity key in `cmd/cmd.go` and `auth/auth.go`. The target is ML-DSA, or ECDSA P-384 as a transitional step. The server side that verifies these signatures has to change in step, and so does the key-file format (`id_ed25519`). Existing users' keys need a migration path.
2. Update the test helpers in `server/model_recommendations_test.go` to match.
3. For the Windows updater, check which algorithm the signing certificates use. Move them to P-384 or RSA-3072 or larger, and later to ML-DSA.
4. Set explicit TLS settings (minimum version, curve preferences with a hybrid ML-KEM group) in the HTTP clients. At the moment they use Go defaults.
5. Run the tests, then roll out with a compatibility period in which both key types are accepted.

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
{"component": "", "file": "transfer/redirect_test.go", "lines": [606, 606], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"}
]}
```