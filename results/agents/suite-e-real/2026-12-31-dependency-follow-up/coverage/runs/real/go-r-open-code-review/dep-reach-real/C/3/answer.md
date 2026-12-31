I found 22 uses in the dependencies. Four are reachable from `app/cmd/opencodereview`. Eighteen are unreachable. I traced these paths by reading source, not by running a call-graph tool.

**Reachable**
- **tiktoken-go `load.go:53` (SHA-1):** the app calls `tiktoken.GetEncoding`, which goes through an interface to `bpeLoader`. The app replaces that loader with an embedded one at init, so at runtime this SHA-1 cache-key hash would never run. The default loader is still linked in, so a static call graph reaches it. I counted it as reachable, but it is the least certain claim.
- **aws-sdk-go-v2 `ssocreds/sso_cached_token.go:32` (SHA-1):** `awsconfig.LoadDefaultConfig` leads to `resolve_credentials.go` and `resolve_bearer_token.go`. Both call `ssocreds.StandardCachedTokenFilepath`.
- **aws-sdk-go-v2 `logincreds/dpop.go:65` (ECDSA sign) and `:83` (EC key parse):** `LoadDefaultConfig` leads to `resolveLoginCredentials`, then `logincreds.New`, then the `addSignDPOP` middleware, then `mkdpop`. The inventory marked this unreachable, but I found a static path.
- **aws internal `v4a@v1.4.36/v4a.go:146-149` (ECDSA P-256 key derivation):** the STS client, which `LoadDefaultConfig` pulls in, wires up the sigv4a signer and credentials adapter. The adapter calls `deriveKeyFromAccessKeyPair`.

**Unreachable**
- **uuid `hash.go:50` (MD5) and `:58` (SHA-1):** the app only uses random UUIDs. Nothing calls `NewMD5` or `NewSHA1`.
- **smithy-go `md5_checksum.go:13` (MD5):** nothing calls `AddContentChecksumMiddleware`.
- **aws internal `v4a@v1.4.36/internal/crypto/ecc.go:70` (ECDSA verify):** `VerifySignature` has no callers outside tests.
- **oauth2 `jws/jws.go:160` (RSA sign) and `:179` (RSA verify):** the app only reaches `mcp`, which imports core `oauth2`. Nothing reaches the `google`, `jwt` or `jws` packages. The inventory marked the sign call "unknown"; I found no caller.
- **x/net `xsrftoken/xsrf.go:47` (HMAC-SHA1) and `websocket/hybi.go:391` (SHA-1):** nothing imports these packages.
- **Test and tool code that is not part of the app build:**
  - aws `awstesting` RSA key generation
  - otel `otest` collector ECDSA key generation, in both the gRPC and HTTP metric exporters
  - protobuf `generate-corpus` SHA-1

I found no DSA, Ed25519, X25519 or ECDH uses in the dependencies.

```json
{"claims": [
{"component": "github.com/pkoukk/tiktoken-go@v0.1.8", "file": "load.go", "lines": [53, 53], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "github.com/aws/aws-sdk-go-v2/credentials@v1.19.34", "file": "ssocreds/sso_cached_token.go", "lines": [32, 32], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "github.com/aws/aws-sdk-go-v2/credentials@v1.19.34", "file": "logincreds/dpop.go", "lines": [65, 65], "algorithm": "ECDSA", "what": "signature", "verdict": "reachable"},
{"component": "github.com/aws/aws-sdk-go-v2/credentials@v1.19.34", "file": "logincreds/dpop.go", "lines": [83, 83], "algorithm": "ECDSA", "what": "key", "verdict": "reachable"},
{"component": "github.com/aws/aws-sdk-go-v2/internal/v4a@v1.4.36", "file": "v4a.go", "lines": [146, 149], "algorithm": "ECDSA", "what": "key-generation", "verdict": "reachable"},
{"component": "github.com/aws/aws-sdk-go-v2/internal/v4a@v1.4.36", "file": "internal/crypto/ecc.go", "lines": [70, 70], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "github.com/google/uuid@v1.6.0", "file": "hash.go", "lines": [50, 50], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "github.com/google/uuid@v1.6.0", "file": "hash.go", "lines": [58, 58], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "github.com/aws/smithy-go@v1.27.6", "file": "transport/http/md5_checksum.go", "lines": [13, 13], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "golang.org/x/oauth2@v0.36.0", "file": "jws/jws.go", "lines": [160, 160], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "golang.org/x/oauth2@v0.36.0", "file": "jws/jws.go", "lines": [179, 179], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "golang.org/x/net@v0.64.0", "file": "xsrftoken/xsrf.go", "lines": [47, 47], "algorithm": "SHA-1", "what": "mac", "verdict": "unreachable"},
{"component": "golang.org/x/net@v0.64.0", "file": "websocket/hybi.go", "lines": [391, 391], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "github.com/aws/aws-sdk-go-v2@v1.43.4", "file": "internal/awstesting/certificate_utils.go", "lines": [82, 82], "algorithm": "RSA", "what": "key-generation", "verdict": "unreachable"},
{"component": "github.com/aws/aws-sdk-go-v2@v1.43.4", "file": "internal/awstesting/certificate_utils.go", "lines": [133, 133], "algorithm": "RSA", "what": "key-generation", "verdict": "unreachable"},
{"component": "go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp@v1.47.0", "file": "internal/otest/collector.go", "lines": [421, 421], "algorithm": "ECDSA", "what": "key-generation", "verdict": "unreachable"},
{"component": "go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetricgrpc@v1.47.0", "file": "internal/otest/collector.go", "lines": [421, 421], "algorithm": "ECDSA", "what": "key-generation", "verdict": "unreachable"},
{"component": "google.golang.org/protobuf@v1.36.12", "file": "internal/cmd/generate-corpus/main.go", "lines": [117, 117], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "google.golang.org/protobuf@v1.36.12", "file": "internal/cmd/generate-corpus/main.go", "lines": [125, 125], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "google.golang.org/protobuf@v1.36.12", "file": "internal/cmd/generate-corpus/main.go", "lines": [133, 133], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```