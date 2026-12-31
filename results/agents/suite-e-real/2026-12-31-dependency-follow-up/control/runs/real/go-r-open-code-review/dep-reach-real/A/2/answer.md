I found 20 uses in the dependencies. 6 are reachable from `app/cmd/opencodereview` and 14 are not. I read the code and traced calls by hand. I did not build the application or run a call-graph tool.

**Reachable**
- **AWS credential and signing chain.** `app/internal/llm/client.go:1300` calls `awsconfig.LoadDefaultConfig`.
  - **`ssocreds/sso_cached_token.go:32` (SHA-1):** `config/resolve_credentials.go` calls `ssocreds.StandardCachedTokenFilepath`.
  - **`logincreds/dpop.go:65` (ECDSA signature) and `:83` (EC private-key parse):** `config/resolve_credentials.go:641` calls `logincreds.New`, and `dpop.go:143` then calls `mkdpop`. `mkdpop` calls `parseKey` and `ecdsa.Sign`.
  - **`internal/v4a/v4a.go:146-151` (ECDSA P-256 key derivation) and `:485` (ECDSA signing):** the STS client always builds a SigV4a signer (`api_client.go:832`), and SigV4a is one of its offered auth schemes. This path is only reachable through interface dispatch, so whether it runs depends on the signing scheme chosen at run time.

**Unreachable**
- **`pkoukk/tiktoken-go` `load.go:53` (SHA-1):** the only caller is the default BPE loader. `app/internal/llm/embedded_loader.go` replaces it in `init()` with an embedded loader, so the cache-key hash never runs. A static call graph that ignores `SetBpeLoader` would call this reachable.
- **`google/uuid` `hash.go:50` (MD5) and `:58` (SHA-1):** `NewMD5` and `NewSHA1` have no callers. The application only uses `uuid.NewString`, `NewRandom` and `Parse`.
- **`smithy-go` `transport/http/md5_checksum.go:13` (MD5):** `computeMD5Checksum` is only reached through `AddContentChecksumMiddleware`, which nothing calls.
- **`internal/v4a/internal/crypto/ecc.go`:** `ECDSAKeyFromPoint` (`:28-41`), `ECDSAPublicKey` (`:45-58`) and `VerifySignature` (`:70`) have no non-test callers.
- **`golang.org/x/oauth2`:** `jws/jws.go:160` and `:179` (RSA PKCS#1 v1.5 sign and verify) and `internal/oauth2.go:20-35` (RSA key parse) are only reached through `oauth2/google` and `oauth2/jwt`. The only importers I found of those two packages are the anthropic `vertex` and `googlecloud` packages and the grpc `credentials/oauth` package. The application doesn't use `vertex` or `googlecloud`, and I found nothing on its path that imports `credentials/oauth`.
- **`golang.org/x/net`:** `xsrftoken/xsrf.go:47` (HMAC-SHA1) and `websocket/hybi.go:391` (SHA-1) are in packages nothing imports.

I left out `x509.ParseCertificate` and the `x509.NewCertPool` calls in grpc and OpenTelemetry. The question only covers RSA, DSA, EC, MD5 and SHA-1, and those calls don't fix one of them. I also left out the `ecdsa`, `rsa` and `elliptic` calls that sit in test-only helpers.

```json
{"claims": [
{"component":"github.com/aws/aws-sdk-go-v2/credentials","file":"ssocreds/sso_cached_token.go","lines":[32,32],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/credentials","file":"logincreds/dpop.go","lines":[65,65],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/credentials","file":"logincreds/dpop.go","lines":[83,83],"algorithm":"ECDSA","what":"key","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/internal/v4a","file":"v4a.go","lines":[146,149],"algorithm":"ECDSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/internal/v4a","file":"v4a.go","lines":[485,485],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/internal/v4a","file":"internal/crypto/ecc.go","lines":[28,41],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2/internal/v4a","file":"internal/crypto/ecc.go","lines":[45,58],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2/internal/v4a","file":"internal/crypto/ecc.go","lines":[70,70],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/pkoukk/tiktoken-go","file":"load.go","lines":[53,53],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/uuid","file":"hash.go","lines":[50,50],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/uuid","file":"hash.go","lines":[58,58],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/aws/smithy-go","file":"transport/http/md5_checksum.go","lines":[13,13],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/oauth2","file":"jws/jws.go","lines":[160,160],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/oauth2","file":"jws/jws.go","lines":[179,179],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/oauth2","file":"internal/oauth2.go","lines":[20,35],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"golang.org/x/net","file":"xsrftoken/xsrf.go","lines":[47,47],"algorithm":"SHA-1","what":"mac","verdict":"unreachable"},
{"component":"golang.org/x/net","file":"websocket/hybi.go","lines":[391,391],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"}
]}
```