Four uses are reachable from `app/cmd/opencodereview`, and six are not. I read the dependency source and the app's imports. I didn't build a call graph with a tool, so reachability comes from tracing imports and callers by hand.

**Reachable**
- **`aws-sdk-go-v2/credentials/logincreds/dpop.go`, ECDSA (P-256) signing at line 65 and `x509.ParseECPrivateKey` at line 83.**
  - The app calls `awsconfig.LoadDefaultConfig` (`app/internal/llm/client.go:1300`).
  - That reaches `resolve_credentials.go:641` (`logincreds.New`), then `provider.go:88` (`addSignDPOP`), then `mkdpop`, which does the signing and key parsing.
- **`aws-sdk-go-v2/credentials/ssocreds/sso_cached_token.go:32`, SHA-1 of the SSO session key.** It is called from `config/resolve_credentials.go:239` and `config/resolve_bearer_token.go:81`.
- **`aws-sdk-go-v2/internal/v4a/v4a.go:60`, `elliptic.P256()`.** It runs in a package `init()`, and the `sts` package imports `v4a`. The ECDSA signing in `v4a.go:485` is wired into `sts` as a SigV4a signer. I did not trace whether the app ever selects it, so only the init-time curve setup is claimed as reachable.
- **`tiktoken-go/load.go:53`, SHA-1 of the blob path for the cache file name.** This one is a judgment call.
  - The app's `init()` swaps in an embedded BPE loader, so at runtime it never goes through `readFileCached`.
  - The default loader is still compiled in and reached through an interface call, so a static call graph would count it as reachable. I marked it reachable on that basis.

**Unreachable**
- **`smithy-go/transport/http/md5_checksum.go:13`, MD5.** Only `AddContentChecksumMiddleware` calls it, and no code in the dependency tree calls that.
- **`uuid/hash.go:50` (MD5) and `uuid/hash.go:58` (SHA-1).** The app only uses `uuid.NewString` and `uuid.NewRandom`, never `NewMD5` or `NewSHA1`.
- **`aws-sdk-go-v2/internal/v4a/internal/crypto/ecc.go:70`, ECDSA verify.** Nothing calls `VerifySignature`.
- **`golang.org/x/oauth2/jws/jws.go:160` and `:179`, RSA PKCS#1 v1.5 sign and verify.** They are reached only through `oauth2/google` and `oauth2/jwt`, which the app never imports. The anthropic `vertex` and `googlecloud` packages that use them are not imported either.
- **`golang.org/x/oauth2/internal/oauth2.go:25` and `:27`, RSA private-key parsing.** Same reason as the `jws` calls above.
- **`golang.org/x/net/xsrftoken/xsrf.go:47`, HMAC-SHA1.** No package in the tree imports it.
- **`golang.org/x/net/websocket/hybi.go:391`, SHA-1.** No package in the tree imports it.

I left out TLS and certificate calls that don't fix an algorithm, such as `tls.X509KeyPair`, `tls.LoadX509KeyPair`, `x509.ParseCertificate` and `tls.Client`/`tls.Server` in grpc and otel. Those are generic TLS or certificate handling, so they don't count as RSA, DSA, EC, MD5 or SHA-1 uses. I also left out test-only and helper code, such as the otel `otest/collector.go` files that call `ecdsa.GenerateKey`.

```json
{"claims": [
{"component": "github.com/aws/aws-sdk-go-v2/credentials", "file": "logincreds/dpop.go", "lines": [65, 65], "algorithm": "ECDSA", "what": "signature", "verdict": "reachable"},
{"component": "github.com/aws/aws-sdk-go-v2/credentials", "file": "logincreds/dpop.go", "lines": [83, 83], "algorithm": "ECDSA", "what": "key", "verdict": "reachable"},
{"component": "github.com/aws/aws-sdk-go-v2/credentials", "file": "ssocreds/sso_cached_token.go", "lines": [32, 32], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "github.com/aws/aws-sdk-go-v2/internal/v4a", "file": "v4a.go", "lines": [60, 60], "algorithm": "ECDSA", "what": "key", "verdict": "reachable"},
{"component": "github.com/aws/aws-sdk-go-v2/internal/v4a", "file": "internal/crypto/ecc.go", "lines": [70, 70], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "github.com/pkoukk/tiktoken-go", "file": "load.go", "lines": [53, 53], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "github.com/aws/smithy-go", "file": "transport/http/md5_checksum.go", "lines": [13, 13], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "github.com/google/uuid", "file": "hash.go", "lines": [50, 50], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "github.com/google/uuid", "file": "hash.go", "lines": [58, 58], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "golang.org/x/oauth2", "file": "jws/jws.go", "lines": [160, 160], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "golang.org/x/oauth2", "file": "jws/jws.go", "lines": [179, 179], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "golang.org/x/oauth2", "file": "internal/oauth2.go", "lines": [25, 27], "algorithm": "RSA", "what": "key", "verdict": "unreachable"},
{"component": "golang.org/x/net", "file": "xsrftoken/xsrf.go", "lines": [47, 47], "algorithm": "SHA-1", "what": "mac", "verdict": "unreachable"},
{"component": "golang.org/x/net", "file": "websocket/hybi.go", "lines": [391, 391], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```