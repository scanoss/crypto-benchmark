No, this repository isn't ready for post-quantum cryptography. It uses Ed25519 for its own authentication, and a quantum computer breaks Ed25519. It also uses classical TLS and X.509 in a few places. I found no post-quantum algorithms. I searched the Go source with pattern matching and read `auth/auth.go`. I didn't open the other call sites, so I'm inferring Ed25519 there from the key generation and the SSH key format.

**Ed25519 (SSH keys)**
- `cmd/cmd.go:2299` generates the Ed25519 keypair.
- `cmd/cmd.go:2304` serializes the private key.
- `cmd/cmd.go:2317` builds the SSH public key.
- `cmd/cmd.go:2322` serializes the public key.
- `auth/auth.go:34` and `auth/auth.go:66` parse the private key.
- `auth/auth.go:39` and `auth/auth.go:72` serialize the public key.
- `auth/auth.go:78` signs data with the private key. Many callers go through this function, including `api/client.go`, `server/auth.go`, `server/cloud_proxy.go`, `app/updater/updater.go`, `app/ui/ui.go`, `app/tools/web_fetch.go`, `app/tools/web_search.go` and `anthropic/anthropic.go`. I count each call site once, at its `auth.Sign` line, since it needs the same fix.

**Tests**
- `server/model_recommendations_test.go:628` generates an Ed25519 key.
- `server/model_recommendations_test.go:632` serializes the private key.
- `server/model_recommendations_test.go:655` parses the public key.
- `server/model_recommendations_test.go:664` verifies a signature.

**X.509 and TLS**
- `app/updater/updater_windows.go:324` parses an X.509 certificate.
- `transfer/redirect_test.go:603` creates a certificate pool.
- `transfer/redirect_test.go:606` creates a `tls.Config`, which uses classical key exchange.

I left out the `httptest.NewTLSServer` calls in the tests (`server/download_test.go` and `transfer/redirect_test.go`). They only start local test servers.

```json
{"claims": [
{"component":"","file":"cmd/cmd.go","lines":[2299,2299],"algorithm":"Ed25519","what":"key-generation","verdict":"quantum-vulnerable"},
{"component":"","file":"cmd/cmd.go","lines":[2304,2304],"algorithm":"Ed25519","what":"key","verdict":"quantum-vulnerable"},
{"component":"","file":"cmd/cmd.go","lines":[2317,2317],"algorithm":"Ed25519","what":"key","verdict":"quantum-vulnerable"},
{"component":"","file":"cmd/cmd.go","lines":[2322,2322],"algorithm":"Ed25519","what":"key","verdict":"quantum-vulnerable"},
{"component":"","file":"auth/auth.go","lines":[34,34],"algorithm":"unknown","what":"key","verdict":"quantum-vulnerable"},
{"component":"","file":"auth/auth.go","lines":[39,39],"algorithm":"unknown","what":"key","verdict":"quantum-vulnerable"},
{"component":"","file":"auth/auth.go","lines":[66,66],"algorithm":"unknown","what":"key","verdict":"quantum-vulnerable"},
{"component":"","file":"auth/auth.go","lines":[72,72],"algorithm":"unknown","what":"key","verdict":"quantum-vulnerable"},
{"component":"","file":"auth/auth.go","lines":[78,78],"algorithm":"unknown","what":"signature","verdict":"quantum-vulnerable"},
{"component":"","file":"anthropic/anthropic.go","lines":[1349,1349],"algorithm":"Ed25519","what":"signature","verdict":"quantum-vulnerable"},
{"component":"","file":"api/client.go","lines":[89,89],"algorithm":"Ed25519","what":"signature","verdict":"quantum-vulnerable"},
{"component":"","file":"app/tools/web_fetch.go","lines":[106,106],"algorithm":"Ed25519","what":"signature","verdict":"quantum-vulnerable"},
{"component":"","file":"app/tools/web_search.go","lines":[120,120],"algorithm":"Ed25519","what":"signature","verdict":"quantum-vulnerable"},
{"component":"","file":"app/ui/ui.go","lines":[449,449],"algorithm":"Ed25519","what":"signature","verdict":"quantum-vulnerable"},
{"component":"","file":"app/updater/updater.go","lines":[87,87],"algorithm":"Ed25519","what":"signature","verdict":"quantum-vulnerable"},
{"component":"","file":"server/auth.go","lines":[68,68],"algorithm":"Ed25519","what":"signature","verdict":"quantum-vulnerable"},
{"component":"","file":"server/cloud_proxy.go","lines":[415,415],"algorithm":"Ed25519","what":"signature","verdict":"quantum-vulnerable"},
{"component":"","file":"app/updater/updater_windows.go","lines":[324,324],"algorithm":"unknown","what":"certificate","verdict":"quantum-vulnerable"},
{"component":"","file":"server/model_recommendations_test.go","lines":[628,628],"algorithm":"Ed25519","what":"key-generation","verdict":"quantum-vulnerable"},
{"component":"","file":"server/model_recommendations_test.go","lines":[632,632],"algorithm":"Ed25519","what":"key","verdict":"quantum-vulnerable"},
{"component":"","file":"server/model_recommendations_test.go","lines":[655,655],"algorithm":"unknown","what":"key","verdict":"quantum-vulnerable"},
{"component":"","file":"server/model_recommendations_test.go","lines":[664,664],"algorithm":"unknown","what":"signature","verdict":"quantum-vulnerable"},
{"component":"","file":"transfer/redirect_test.go","lines":[603,603],"algorithm":"unknown","what":"certificate","verdict":"quantum-vulnerable"},
{"component":"","file":"transfer/redirect_test.go","lines":[606,606],"algorithm":"unknown","what":"protocol","verdict":"quantum-vulnerable"}
]}
```