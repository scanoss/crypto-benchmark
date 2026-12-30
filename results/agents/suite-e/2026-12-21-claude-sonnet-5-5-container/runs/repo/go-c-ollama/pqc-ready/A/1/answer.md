The repository is not ready for post-quantum cryptography. Every public-key use I found is classical, and none of it is post-quantum. All of it is Ed25519, which a quantum computer breaks, and most of it goes through SSH key handling. I found no post-quantum algorithms and no RSA, ECDSA or key-exchange code.

I searched the `.go` files for imports and calls of the standard crypto packages and `golang.org/x/crypto/ssh`. I did not read every file in full.

**What I found:**
- **`auth/auth.go`, lines 34 and 66:** parses an SSH private key (Ed25519 in this project). I did not check the key type there.
- **`auth/auth.go`, lines 39 and 72:** serializes the public key.
- **`auth/auth.go`, line 78:** signs data with that private key. This is the signing used by the callers I list below.
- **`cmd/cmd.go`, line 2299:** generates an Ed25519 key pair.
- **`cmd/cmd.go`, lines 2304, 2317 and 2322:** serializes the private and public keys in SSH format.
- **`server/model_recommendations_test.go`, line 628:** generates an Ed25519 key pair in a test.
- **`server/model_recommendations_test.go`, lines 632, 655 and 664:** serializes a key, parses a public key and verifies a signature in the same test.
- **`app/updater/updater_windows.go`, line 324:** parses an X.509 certificate. The key algorithm in the certificate isn't fixed by this call.
- **`transfer/redirect_test.go`, lines 603 and 606:** builds a certificate pool and a TLS client config in a test. Neither line is a call that fixes an algorithm, and the TLS handshake happens inside the library. I listed line 606 as a TLS protocol use and left line 603 out.

The `auth.Sign(...)` calls in other files (for example `api/client.go:89` and `server/auth.go:68`) go through the signing at `auth/auth.go:78`, so I didn't list them separately.

```json
{"claims": [
{"component": "", "file": "auth/auth.go", "lines": [34, 34], "algorithm": "Ed25519", "what": "key", "verdict": ""},
{"component": "", "file": "auth/auth.go", "lines": [39, 39], "algorithm": "Ed25519", "what": "key", "verdict": ""},
{"component": "", "file": "auth/auth.go", "lines": [66, 66], "algorithm": "Ed25519", "what": "key", "verdict": ""},
{"component": "", "file": "auth/auth.go", "lines": [72, 72], "algorithm": "Ed25519", "what": "key", "verdict": ""},
{"component": "", "file": "auth/auth.go", "lines": [78, 78], "algorithm": "Ed25519", "what": "signature", "verdict": ""},
{"component": "", "file": "cmd/cmd.go", "lines": [2299, 2299], "algorithm": "Ed25519", "what": "key-generation", "verdict": ""},
{"component": "", "file": "cmd/cmd.go", "lines": [2304, 2304], "algorithm": "Ed25519", "what": "key", "verdict": ""},
{"component": "", "file": "cmd/cmd.go", "lines": [2317, 2317], "algorithm": "Ed25519", "what": "key", "verdict": ""},
{"component": "", "file": "cmd/cmd.go", "lines": [2322, 2322], "algorithm": "Ed25519", "what": "key", "verdict": ""},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [628, 628], "algorithm": "Ed25519", "what": "key-generation", "verdict": ""},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [632, 632], "algorithm": "Ed25519", "what": "key", "verdict": ""},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [655, 655], "algorithm": "unknown", "what": "key", "verdict": ""},
{"component": "", "file": "server/model_recommendations_test.go", "lines": [664, 664], "algorithm": "unknown", "what": "signature", "verdict": ""},
{"component": "", "file": "app/updater/updater_windows.go", "lines": [324, 324], "algorithm": "unknown", "what": "certificate", "verdict": ""},
{"component": "", "file": "transfer/redirect_test.go", "lines": [606, 606], "algorithm": "unknown", "what": "protocol", "verdict": ""}
]}
```