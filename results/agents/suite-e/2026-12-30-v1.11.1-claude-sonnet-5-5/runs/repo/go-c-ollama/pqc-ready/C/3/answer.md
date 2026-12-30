**The repository is not ready for post-quantum cryptography.** All the quantum-vulnerable public-key use is Ed25519 (directly or through SSH keys) and X.509 certificate parsing. I found no post-quantum algorithms anywhere. The project's other cryptography is SHA-256, MD5 and random-number generation. Quantum computers don't break those in the same way.

The scanner flagged only Ed25519 key generation as vulnerable. I added the other uses below from the scanner's findings and a grep of the `.go` files. The SSH key calls take the algorithm from the key file, so I labelled them Ed25519 because that is what `cmd/cmd.go` generates. The signing key in `auth/auth.go` could be another type if a user supplies their own key file.

**Ed25519 (keys and signatures)**
- `cmd/cmd.go:2299`: generates the Ed25519 key pair in `initializeKeypair`.
- `cmd/cmd.go:2304`: serializes the private key to SSH format.
- `cmd/cmd.go:2317`: wraps the public key as an SSH public key.
- `cmd/cmd.go:2322`: serializes the public key in authorized-keys format.
- `auth/auth.go:34`: parses the SSH private key.
- `auth/auth.go:39`: serializes the public key.
- `auth/auth.go:66`: parses the SSH private key again, before signing.
- `auth/auth.go:72`: serializes the public key again.
- `auth/auth.go:78`: signs with the private key.
- `server/model_recommendations_test.go:628`: generates an Ed25519 key in a test.
- `server/model_recommendations_test.go:632`: serializes the private key in a test.
- `server/model_recommendations_test.go:655`: parses an SSH public key in a test.
- `server/model_recommendations_test.go:664`: verifies a signature in a test.

**X.509 certificates**
- `app/updater/updater_windows.go:324`: parses the signer certificate of a Windows installer. This is part of the updater's signature check. The certificate's algorithm isn't fixed in code, but it is almost certainly RSA or ECDSA and so is quantum-vulnerable.
- `app/updater/updater_windows.go:275-287`: reads the PKCS#7 signature and certificate store with the Windows `CryptQueryObject` API. This is the same updater check.

**TLS (test code only)**
- `transfer/redirect_test.go:603-606`: builds a certificate pool and a `tls.Config`. Key exchange and certificates in TLS are quantum-vulnerable, but this runs only in tests.
- `httptest.NewTLSServer` calls in `server/download_test.go` (lines 41 and 144) and `transfer/redirect_test.go` (lines 317, 350 and 552) are also test-only TLS.

I left the TLS lines out of the claims below because the scanner shows no specific algorithm for them. I added the two certificate uses and the Ed25519 SSH calls myself.

```json
{"claims": [
{"component":"","file":"cmd/cmd.go","lines":[2299,2299],"algorithm":"Ed25519","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"cmd/cmd.go","lines":[2304,2304],"algorithm":"Ed25519","what":"key","verdict":"vulnerable"},
{"component":"","file":"cmd/cmd.go","lines":[2317,2317],"algorithm":"Ed25519","what":"key","verdict":"vulnerable"},
{"component":"","file":"cmd/cmd.go","lines":[2322,2322],"algorithm":"Ed25519","what":"key","verdict":"vulnerable"},
{"component":"","file":"auth/auth.go","lines":[34,34],"algorithm":"Ed25519","what":"key","verdict":"vulnerable"},
{"component":"","file":"auth/auth.go","lines":[39,39],"algorithm":"Ed25519","what":"key","verdict":"vulnerable"},
{"component":"","file":"auth/auth.go","lines":[66,66],"algorithm":"Ed25519","what":"key","verdict":"vulnerable"},
{"component":"","file":"auth/auth.go","lines":[72,72],"algorithm":"Ed25519","what":"key","verdict":"vulnerable"},
{"component":"","file":"auth/auth.go","lines":[78,78],"algorithm":"Ed25519","what":"signature","verdict":"vulnerable"},
{"component":"","file":"server/model_recommendations_test.go","lines":[628,628],"algorithm":"Ed25519","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"server/model_recommendations_test.go","lines":[632,632],"algorithm":"Ed25519","what":"key","verdict":"vulnerable"},
{"component":"","file":"server/model_recommendations_test.go","lines":[655,655],"algorithm":"Ed25519","what":"key","verdict":"vulnerable"},
{"component":"","file":"server/model_recommendations_test.go","lines":[664,664],"algorithm":"Ed25519","what":"signature","verdict":"vulnerable"},
{"component":"","file":"app/updater/updater_windows.go","lines":[324,324],"algorithm":"unknown","what":"certificate","verdict":"vulnerable"},
{"component":"","file":"app/updater/updater_windows.go","lines":[275,287],"algorithm":"unknown","what":"certificate","verdict":"vulnerable"}
]}
```