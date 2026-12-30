**The repository is not ready for post-quantum cryptography.** Its public-key cryptography is Ed25519 (and SSH keys, which are Ed25519 here). It is used for request signing and for key generation. A quantum computer breaks all of it. I found no post-quantum algorithm anywhere. The other crypto in the code is SHA-256, MD5 and random-number generation. A quantum computer doesn't break those the same way, so I left them out.

The Go files that use quantum-vulnerable public-key crypto:

- **Key generation, `cmd/cmd.go:2299`.** `ed25519.GenerateKey` makes the user's identity keypair.
- **Key serialization, `cmd/cmd.go:2304`, `2317` and `2322`.** `ssh.MarshalPrivateKey`, `ssh.NewPublicKey` and `ssh.MarshalAuthorizedKey` write that keypair out in SSH format.
- **Key parsing, `auth/auth.go:34`, `39`, `66` and `72`.** `ssh.ParsePrivateKey` and `ssh.MarshalAuthorizedKey` load the SSH key and derive its public key.
- **Signing, `auth/auth.go:78`.** `privateKey.Sign` signs challenges and requests. `auth.Sign` is called from `api/client.go`, `server/auth.go`, `server/cloud_proxy.go`, `anthropic/anthropic.go`, `app/tools/web_fetch.go`, `app/tools/web_search.go`, `app/ui/ui.go` and `app/updater/updater.go`. Those callers are not separate uses.
- **Certificate parsing, `app/updater/updater_windows.go:324`.** `x509.ParseCertificate` reads the signer certificate of the Windows installer. The algorithm isn't fixed by the call. Windows Authenticode certificates are usually RSA or ECDSA.
- **Certificate parsing, `app/updater/updater_windows.go:275-287`.** `windows.CryptQueryObject` reads the PKCS7 signature of the installer.
- **Test code, `server/model_recommendations_test.go:628`, `632`, `655` and `664`.** These lines generate, marshal and parse Ed25519 keys, and verify an Ed25519 signature.
- **Test TLS, `transfer/redirect_test.go:603` and `606`.** `x509.NewCertPool` and a `tls.Config` open a TLS context. The key exchange comes from the Go TLS defaults and isn't visible in this code.
- **Test TLS servers, `server/download_test.go:41` and `144`, and `transfer/redirect_test.go:317`, `350` and `552`.** `httptest.NewTLSServer` opens a TLS server with default settings.

I gave the Windows updater lines and the TLS test lines the algorithm "unknown", because the call doesn't fix one.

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
{"component":"","file":"app/updater/updater_windows.go","lines":[275,287],"algorithm":"unknown","what":"certificate","verdict":"vulnerable"},
{"component":"","file":"app/updater/updater_windows.go","lines":[324,324],"algorithm":"unknown","what":"certificate","verdict":"vulnerable"},
{"component":"","file":"server/model_recommendations_test.go","lines":[628,628],"algorithm":"Ed25519","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"server/model_recommendations_test.go","lines":[632,632],"algorithm":"Ed25519","what":"key","verdict":"vulnerable"},
{"component":"","file":"server/model_recommendations_test.go","lines":[655,655],"algorithm":"Ed25519","what":"key","verdict":"vulnerable"},
{"component":"","file":"server/model_recommendations_test.go","lines":[664,664],"algorithm":"Ed25519","what":"signature","verdict":"vulnerable"},
{"component":"","file":"transfer/redirect_test.go","lines":[606,606],"algorithm":"unknown","what":"protocol","verdict":"vulnerable"},
{"component":"","file":"server/download_test.go","lines":[41,48],"algorithm":"unknown","what":"protocol","verdict":"vulnerable"},
{"component":"","file":"server/download_test.go","lines":[144,147],"algorithm":"unknown","what":"protocol","verdict":"vulnerable"},
{"component":"","file":"transfer/redirect_test.go","lines":[317,322],"algorithm":"unknown","what":"protocol","verdict":"vulnerable"},
{"component":"","file":"transfer/redirect_test.go","lines":[350,363],"algorithm":"unknown","what":"protocol","verdict":"vulnerable"},
{"component":"","file":"transfer/redirect_test.go","lines":[552,554],"algorithm":"unknown","what":"protocol","verdict":"vulnerable"}
]}
```