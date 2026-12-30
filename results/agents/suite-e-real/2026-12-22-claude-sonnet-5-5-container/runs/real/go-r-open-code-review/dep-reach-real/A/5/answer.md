Eleven uses of the algorithms you listed turn up in the dependencies. Five are reachable from `app/cmd/opencodereview` and six are not. The reachability calls come from reading imports and call sites with grep. I did not build a call graph.

**Reachable**
- **`aws-sdk-go-v2/credentials` `ssocreds/sso_cached_token.go:32` (SHA-1).** `StandardCachedTokenFilepath` hashes the SSO session key to name the cache file. It is called from `aws-sdk-go-v2/config`, which the application uses for Bedrock.
- **`aws-sdk-go-v2/credentials` `logincreds/dpop.go:83` (ECDSA key parse).** `x509.ParseECPrivateKey` parses the DPoP key.
- **`aws-sdk-go-v2/credentials` `logincreds/dpop.go:65` (ECDSA sign).** `ecdsa.Sign` signs the DPoP proof. `mkdpop` is called from the login-credentials provider, which `config` wires in.
- **`aws-sdk-go-v2/internal/v4a` `v4a.go:146-148` (ECDSA P-256 key derivation) and `v4a.go:485` (ECDSA sign).** The `sts` client registers the SigV4a signer, and `config` pulls in `sts`. This one is the least certain, because STS probably never picks SigV4a at runtime. I counted it reachable because a static call path exists through the registered signer interface.

**Unreachable**
- **`pkoukk/tiktoken-go` `load.go:53` (SHA-1).** Only the default network loader calls it. The application's `embedded_loader.go` replaces that loader at startup.
- **`google/uuid` `hash.go:50` (MD5) and `hash.go:58` (SHA-1).** These sit in `NewMD5` and `NewSHA1`, which nothing calls. The application only uses `NewString`, `NewRandom` and `Parse`.
- **`aws/smithy-go` `transport/http/md5_checksum.go:13` (MD5).** It is reached only through `AddContentChecksumMiddleware`, which nothing calls.
- **`x/net` `xsrftoken/xsrf.go:47` (HMAC-SHA-1) and `websocket/hybi.go:391` (SHA-1).** Nothing the application reaches imports either package.
- **`x/oauth2` `jws/jws.go:160` and `jws/jws.go:179` (RSA signature and verify).** Only the `google` and `jwt` subpackages and Anthropic's `vertex` and `googlecloud` packages import `jws`. The application imports none of them.
- **`aws-sdk-go-v2/internal/v4a` `internal/crypto/ecc.go:70` (ECDSA verify).** Nothing outside tests calls `VerifySignature`.

The `x/oauth2` key parse in `internal/oauth2.go` (around lines 25-32) is unreachable for the same reason as `jws`, but I did not list it as a claim.

```json
{"claims": [
{"component": "github.com/aws/aws-sdk-go-v2/credentials", "file": "ssocreds/sso_cached_token.go", "lines": [32, 32], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "github.com/aws/aws-sdk-go-v2/credentials", "file": "logincreds/dpop.go", "lines": [83, 83], "algorithm": "ECDSA", "what": "key", "verdict": "reachable"},
{"component": "github.com/aws/aws-sdk-go-v2/credentials", "file": "logincreds/dpop.go", "lines": [65, 65], "algorithm": "ECDSA", "what": "signature", "verdict": "reachable"},
{"component": "github.com/aws/aws-sdk-go-v2/internal/v4a", "file": "v4a.go", "lines": [146, 148], "algorithm": "ECDSA", "what": "key-generation", "verdict": "reachable"},
{"component": "github.com/aws/aws-sdk-go-v2/internal/v4a", "file": "v4a.go", "lines": [485, 485], "algorithm": "ECDSA", "what": "signature", "verdict": "reachable"},
{"component": "github.com/aws/aws-sdk-go-v2/internal/v4a", "file": "internal/crypto/ecc.go", "lines": [70, 70], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "github.com/pkoukk/tiktoken-go", "file": "load.go", "lines": [53, 53], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "github.com/google/uuid", "file": "hash.go", "lines": [50, 50], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "github.com/google/uuid", "file": "hash.go", "lines": [58, 58], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "github.com/aws/smithy-go", "file": "transport/http/md5_checksum.go", "lines": [13, 13], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "golang.org/x/net", "file": "xsrftoken/xsrf.go", "lines": [47, 47], "algorithm": "SHA-1", "what": "mac", "verdict": "unreachable"},
{"component": "golang.org/x/net", "file": "websocket/hybi.go", "lines": [391, 391], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "golang.org/x/oauth2", "file": "jws/jws.go", "lines": [160, 160], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "golang.org/x/oauth2", "file": "jws/jws.go", "lines": [179, 179], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"}
]}
```