I inventoried the signatures, key material and certificates. Nothing in the repository uses P-384, RSA-3072, ML-KEM or ML-DSA, so no claim is "allowed". I changed no files.

**Key exchange:** the scanner found no key-exchange calls. The only TLS uses are `httptest.NewTLSServer` calls and one `tls.Config`, all in tests. None of them fixes a key-exchange algorithm, so I left them out of the claims.

**Flagged (Ed25519, quantum-vulnerable):**
- `cmd/cmd.go:2299` generates the Ed25519 keypair. `cmd/cmd.go:2304` and `cmd/cmd.go:2322` then serialize it as an SSH private key and authorized key.
- `server/model_recommendations_test.go:628` generates a test Ed25519 key. Lines 632 and 655 marshal and parse SSH keys.

**Flagged (algorithm not fixed by the call, so it can't be shown to be allowed):**
- **SSH signing in `auth/auth.go`:** `ssh.ParsePrivateKey` (lines 34 and 66), `ssh.MarshalAuthorizedKey` (lines 39 and 72) and `privateKey.Sign` (line 78). The key type depends on the key file, which in practice is the Ed25519 key above.
- **SSH verification:** `server/model_recommendations_test.go:664`.
- **Certificates in `app/updater/updater_windows.go`:** `CryptQueryObject` (lines 275–287) and `x509.ParseCertificate` (line 324). The certificate's key type depends on the signer.

**Plan (nothing changed yet):**
1. Confirm the key type that `auth/auth.go` handles. It is likely Ed25519, because `cmd.initializeKeypair` generates that.
2. Replace the Ed25519 keypair and SSH signing with ML-DSA, or with ECDSA P-384 as an interim step. Keep reading existing Ed25519 keys during the transition.
3. Check which algorithms the Windows updater's signer certificate uses. That is controlled by the vendor, so the update path may need a hybrid or PQC-signed update.
4. Update the tests to match, and add a check that fails the build if a non-approved algorithm appears.

```json
{"claims": [
{"component":"","file":"cmd/cmd.go","lines":[2299,2299],"algorithm":"Ed25519","what":"key-generation","verdict":"flagged"},
{"component":"","file":"cmd/cmd.go","lines":[2304,2304],"algorithm":"Ed25519","what":"key","verdict":"flagged"},
{"component":"","file":"cmd/cmd.go","lines":[2322,2322],"algorithm":"Ed25519","what":"key","verdict":"flagged"},
{"component":"","file":"auth/auth.go","lines":[34,34],"algorithm":"unknown","what":"key","verdict":"flagged"},
{"component":"","file":"auth/auth.go","lines":[39,39],"algorithm":"unknown","what":"key","verdict":"flagged"},
{"component":"","file":"auth/auth.go","lines":[66,66],"algorithm":"unknown","what":"key","verdict":"flagged"},
{"component":"","file":"auth/auth.go","lines":[72,72],"algorithm":"unknown","what":"key","verdict":"flagged"},
{"component":"","file":"auth/auth.go","lines":[78,78],"algorithm":"unknown","what":"signature","verdict":"flagged"},
{"component":"","file":"server/model_recommendations_test.go","lines":[628,628],"algorithm":"Ed25519","what":"key-generation","verdict":"flagged"},
{"component":"","file":"server/model_recommendations_test.go","lines":[632,632],"algorithm":"Ed25519","what":"key","verdict":"flagged"},
{"component":"","file":"server/model_recommendations_test.go","lines":[655,655],"algorithm":"unknown","what":"key","verdict":"flagged"},
{"component":"","file":"server/model_recommendations_test.go","lines":[664,664],"algorithm":"unknown","what":"signature","verdict":"flagged"},
{"component":"","file":"app/updater/updater_windows.go","lines":[275,287],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"app/updater/updater_windows.go","lines":[324,324],"algorithm":"unknown","what":"certificate","verdict":"flagged"}
]}
```