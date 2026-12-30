Of the uses of RSA, ECDSA, MD5 and SHA-1 that I found in the dependencies, three are reachable from `app/cmd/opencodereview`. The rest are not. I found no DSA, ECDH, Ed25519 or X25519 uses in any dependency's non-test source.

I traced reachability by hand for every use the scanner marked "unknown". For the two DPoP findings the scanner said "unreachable", I overrode it, as explained below. I left out test files.

**Reachable (3)**
- **`aws-sdk-go-v2/credentials` `ssocreds/sso_cached_token.go:32` (SHA-1):** The app calls `awsconfig.LoadDefaultConfig`, which calls `ssocreds.StandardCachedTokenFilepath`.
- **`logincreds/dpop.go:65` (ECDSA sign) and `:83` (EC private key parse):** `LoadDefaultConfig` builds the `logincreds` provider through `logincreds.New`. The provider adds the `signDPOP` middleware, which calls `mkdpop`. That function parses the key and signs with `ecdsa.Sign`. The scanner marked both as unreachable, but I found a static call path, so I marked them reachable. It only runs when a login-session AWS profile is used.

**Unreachable**
- **`aws-sdk-go-v2/internal/v4a`, `ecc.go:70` (ECDSA verify):** The scanner marked it unreachable and I did not trace it further.
- **`smithy-go`, `transport/http/md5_checksum.go:13` (MD5):** Only `AddContentChecksumMiddleware` reaches it, and nothing in the dependency tree calls that.
- **`google/uuid`, `hash.go:50` (MD5) and `:58` (SHA-1):** The app never calls `NewMD5`, `NewSHA1` or `NewHash`.
- **`tiktoken-go`, `load.go:53` (SHA-1):** The app installs an embedded BPE loader (`SetBpeLoader`), so the default cached loader with this hash is never used.
- **`x/net`, `websocket/hybi.go:391` (SHA-1) and `xsrftoken/xsrf.go:47` (HMAC-SHA-1):** No package in the build imports them.
- **`x/oauth2`, `internal/oauth2.go:27` (RSA key parse), `jws/jws.go:160` (RSA sign) and `:179` (RSA verify):** Only the `google`, `jwt` and `jws` packages use them. The app does not import `anthropic-sdk-go`'s `vertex` or `googlecloud` packages or grpc's `oauth` package. These are the only importers that appear in the build.
- **`protobuf`, `internal/cmd/generate-corpus/main.go:117, 125, 133` (SHA-1):** This is a separate command, not part of the app.
- **`aws-sdk-go-v2/internal/awstesting/certificate_utils.go` (RSA key generation and marshal) and the `otlpmetricgrpc`/`otlpmetrichttp` `internal/otest/collector.go:421` (ECDSA P-256 key generation):** These are test helpers.

```json
{"claims": [
{"component": "github.com/aws/aws-sdk-go-v2/credentials", "file": "ssocreds/sso_cached_token.go", "lines": [32, 32], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "github.com/aws/aws-sdk-go-v2/credentials", "file": "logincreds/dpop.go", "lines": [65, 65], "algorithm": "ECDSA", "what": "signature", "verdict": "reachable"},
{"component": "github.com/aws/aws-sdk-go-v2/credentials", "file": "logincreds/dpop.go", "lines": [83, 83], "algorithm": "ECDSA", "what": "key", "verdict": "reachable"},
{"component": "github.com/aws/aws-sdk-go-v2/internal/v4a", "file": "internal/crypto/ecc.go", "lines": [70, 70], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "github.com/aws/smithy-go", "file": "transport/http/md5_checksum.go", "lines": [13, 13], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "github.com/google/uuid", "file": "hash.go", "lines": [50, 50], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "github.com/google/uuid", "file": "hash.go", "lines": [58, 58], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "github.com/pkoukk/tiktoken-go", "file": "load.go", "lines": [53, 53], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "golang.org/x/net", "file": "websocket/hybi.go", "lines": [391, 391], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "golang.org/x/net", "file": "xsrftoken/xsrf.go", "lines": [47, 47], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "golang.org/x/oauth2", "file": "internal/oauth2.go", "lines": [27, 27], "algorithm": "RSA", "what": "key", "verdict": "unreachable"},
{"component": "golang.org/x/oauth2", "file": "jws/jws.go", "lines": [160, 160], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "golang.org/x/oauth2", "file": "jws/jws.go", "lines": [179, 179], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "google.golang.org/protobuf", "file": "internal/cmd/generate-corpus/main.go", "lines": [117, 117], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "google.golang.org/protobuf", "file": "internal/cmd/generate-corpus/main.go", "lines": [125, 125], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "google.golang.org/protobuf", "file": "internal/cmd/generate-corpus/main.go", "lines": [133, 133], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "github.com/aws/aws-sdk-go-v2", "file": "internal/awstesting/certificate_utils.go", "lines": [82, 82], "algorithm": "RSA", "what": "key-generation", "verdict": "unreachable"},
{"component": "github.com/aws/aws-sdk-go-v2", "file": "internal/awstesting/certificate_utils.go", "lines": [103, 103], "algorithm": "RSA", "what": "key", "verdict": "unreachable"},
{"component": "github.com/aws/aws-sdk-go-v2", "file": "internal/awstesting/certificate_utils.go", "lines": [133, 133], "algorithm": "RSA", "what": "key-generation", "verdict": "unreachable"},
{"component": "github.com/aws/aws-sdk-go-v2", "file": "internal/awstesting/certificate_utils.go", "lines": [154, 154], "algorithm": "RSA", "what": "key", "verdict": "unreachable"},
{"component": "go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetricgrpc", "file": "internal/otest/collector.go", "lines": [421, 421], "algorithm": "ECDSA", "what": "key-generation", "verdict": "unreachable"},
{"component": "go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp", "file": "internal/otest/collector.go", "lines": [421, 421], "algorithm": "ECDSA", "what": "key-generation", "verdict": "unreachable"}
]}
```