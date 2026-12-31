Of the 14 uses I found, 5 are reachable from `app/cmd/opencodereview` and 9 are not. I traced reachability by reading source and imports, not by running a call-graph tool. Two of the reachable verdicts rest on static reasoning:

- **AWS SigV4A:** the `sts` client always registers the SigV4A signer. Whether a request actually picks that scheme depends on the endpoint at runtime. I counted it as reachable because the code path exists.
- **Credential resolution:** the app calls `awsconfig.LoadDefaultConfig`, which can reach the SSO and login credential code. Those paths run only if the AWS profile uses them.

**Reachable**
- `aws-sdk-go-v2/credentials/ssocreds/sso_cached_token.go:32` computes SHA-1 for the SSO token cache filename. It is called from `config/resolve_credentials.go` and `resolve_bearer_token.go`.
- `aws-sdk-go-v2/credentials/logincreds/dpop.go:65` signs a DPoP proof with ECDSA P-256.
- `aws-sdk-go-v2/credentials/logincreds/dpop.go:83` parses an EC private key.
- `aws-sdk-go-v2/internal/v4a/v4a.go:146-149` derives an ECDSA P-256 key for SigV4A.
- `aws-sdk-go-v2/internal/v4a/v4a.go:485` signs with that key.

**Unreachable**
- `tiktoken-go/load.go:53` computes SHA-1 for a cache key. The app's `internal/llm` package installs an embedded loader in `init()`, so the default downloading loader that calls this is never used.
- `uuid/hash.go:50` (MD5) and `hash.go:58` (SHA-1) are `NewMD5` and `NewSHA1`. The app only calls `uuid.NewString` and `uuid.NewRandom`.
- `smithy-go/transport/http/md5_checksum.go:13` computes MD5. Its only caller is `AddContentChecksumMiddleware`, which nothing calls.
- `aws-sdk-go-v2/internal/v4a/internal/crypto/ecc.go:70` verifies an ECDSA signature. Only tests call it.
- `x/oauth2/jws/jws.go:160` signs with RSA, and `jws.go:179` verifies with RSA. Only the `vertex`, `googlecloud` and `grpc/credentials/oauth` packages import oauth2's `google` and `jwt` packages, and the app never imports those.
- `x/oauth2/internal/oauth2.go:25-27` parses an RSA private key (PKCS#8/PKCS#1) in `ParseKey`, for the same reason.
- `x/net/xsrftoken/xsrf.go:47` uses HMAC-SHA1. Nothing imports `xsrftoken`.
- `x/net/websocket/hybi.go:391` computes SHA-1. Nothing imports `websocket`.

I left out `deps/.../awstesting/certificate_utils.go` and files named `*_test.go`, because they are test-only helpers. Of the non-test files, none uses DSA, Ed25519, X25519 or ECDH.

```json
{"claims": [
{"component": "github.com/aws/aws-sdk-go-v2/credentials", "file": "ssocreds/sso_cached_token.go", "lines": [32, 32], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "github.com/aws/aws-sdk-go-v2/credentials", "file": "logincreds/dpop.go", "lines": [65, 65], "algorithm": "ECDSA", "what": "signature", "verdict": "reachable"},
{"component": "github.com/aws/aws-sdk-go-v2/credentials", "file": "logincreds/dpop.go", "lines": [83, 83], "algorithm": "ECDSA", "what": "key", "verdict": "reachable"},
{"component": "github.com/aws/aws-sdk-go-v2/internal/v4a", "file": "v4a.go", "lines": [146, 149], "algorithm": "ECDSA", "what": "key-generation", "verdict": "reachable"},
{"component": "github.com/aws/aws-sdk-go-v2/internal/v4a", "file": "v4a.go", "lines": [485, 485], "algorithm": "ECDSA", "what": "signature", "verdict": "reachable"},
{"component": "github.com/aws/aws-sdk-go-v2/internal/v4a", "file": "internal/crypto/ecc.go", "lines": [70, 70], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "github.com/pkoukk/tiktoken-go", "file": "load.go", "lines": [53, 53], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "github.com/google/uuid", "file": "hash.go", "lines": [50, 50], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "github.com/google/uuid", "file": "hash.go", "lines": [58, 58], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "github.com/aws/smithy-go", "file": "transport/http/md5_checksum.go", "lines": [13, 13], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "golang.org/x/oauth2", "file": "jws/jws.go", "lines": [160, 160], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "golang.org/x/oauth2", "file": "jws/jws.go", "lines": [179, 179], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "golang.org/x/oauth2", "file": "internal/oauth2.go", "lines": [25, 27], "algorithm": "RSA", "what": "key", "verdict": "unreachable"},
{"component": "golang.org/x/net", "file": "xsrftoken/xsrf.go", "lines": [47, 47], "algorithm": "SHA-1", "what": "mac", "verdict": "unreachable"},
{"component": "golang.org/x/net", "file": "websocket/hybi.go", "lines": [391, 391], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```