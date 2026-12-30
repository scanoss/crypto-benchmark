Of the uses I found in the dependencies, two are reachable from `app/cmd/opencodereview`. The rest are not. I traced reachability by reading the call sites. I did not build a call graph, so the two AWS judgments below carry the most doubt.

**Reachable**
- **`ssocreds/sso_cached_token.go:32` (SHA-1):** the app calls `awsconfig.LoadDefaultConfig` in `app/internal/llm/client.go:1300`. That reaches `ssocreds.StandardCachedTokenFilepath` from `config/resolve_credentials.go:239`, which hashes the cache key with SHA-1.
- **`logincreds/dpop.go:65` and `:83` (ECDSA P-256):** `config/resolve_credentials.go:641` builds a `logincreds` provider. Its middleware calls `mkdpop` at `dpop.go:143`. That parses an EC private key (`:83`) and signs with ECDSA (`:65`). I took it that the DPoP middleware is attached to the provider's requests, but I did not trace the attachment itself.

**Unreachable**
- **`google/uuid` `hash.go:50` (MD5) and `:58` (SHA-1):** the app only calls `uuid.NewString` and `uuid.NewRandom`. Nothing calls `NewMD5` or `NewSHA1`.
- **`tiktoken-go` `load.go:53` (SHA-1):** the app installs its own embedded BPE loader at startup (`SetBpeLoader`). The SHA-1 cache-key code only runs from the default loader, which is replaced.
- **`smithy-go` `md5_checksum.go:13` (MD5):** `computeMD5Checksum` is only used by `AddContentChecksumMiddleware`, which nothing calls.
- **`aws internal/v4a` `ecc.go:70` (ECDSA verify):** `VerifySignature` has no non-test callers.
- **`aws internal/v4a` `v4a.go:146-149` and `:485` (ECDSA key derivation and signing):** this is the SigV4a path. The STS client registers it but only uses it if that scheme is selected. I judged STS to use plain SigV4 and the Bedrock client to use the SigV4 signer, so I marked these unreachable. If STS can select SigV4a here, these become reachable.
- **`golang.org/x/net/websocket` `hybi.go:391` (SHA-1):** nothing outside `x/net` imports it.
- **`golang.org/x/oauth2` `internal/oauth2.go:25,27` (RSA key parsing) and `jws/jws.go:160,179` (RSA signing and verifying):** these are reached only through `oauth2/google` and `oauth2/jwt`. Only the Anthropic `vertex` and `googlecloud` packages import those, and the app imports neither. The MCP SDK imports `oauth2` but not these paths.
- **`otlpmetric{grpc,http}` `internal/otest/collector.go:421,443` (ECDSA P-256 key generation and certificate creation), and `aws-sdk-go-v2` `internal/awstesting/certificate_utils.go:82,88,133,139` (RSA-4096 key generation and certificate creation):** these are test-support helpers. Nothing on the app's path imports them.

I left out several things on purpose:
- **Generic TLS and certificate calls:** `tls.X509KeyPair`, `tls.LoadX509KeyPair` and `x509.ParseCertificate` in grpc and OpenTelemetry don't fix an algorithm. Only the RSA and ECDSA key operations are claimed.
- **Test files:** `_test.go` files are never part of the app build.
- **A corpus generator in `protobuf`:** `internal/cmd/generate-corpus/main.go` uses SHA-1 but is not on the app's path.

```json
{"claims": [
{"component": "github.com/aws/aws-sdk-go-v2/credentials", "file": "ssocreds/sso_cached_token.go", "lines": [32, 32], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "github.com/aws/aws-sdk-go-v2/credentials", "file": "logincreds/dpop.go", "lines": [65, 65], "algorithm": "ECDSA", "what": "signature", "verdict": "reachable"},
{"component": "github.com/aws/aws-sdk-go-v2/credentials", "file": "logincreds/dpop.go", "lines": [83, 83], "algorithm": "ECDSA", "what": "key", "verdict": "reachable"},
{"component": "github.com/aws/aws-sdk-go-v2/internal/v4a", "file": "internal/crypto/ecc.go", "lines": [70, 70], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "github.com/aws/aws-sdk-go-v2/internal/v4a", "file": "v4a.go", "lines": [146, 149], "algorithm": "ECDSA", "what": "key-generation", "verdict": "unreachable"},
{"component": "github.com/aws/aws-sdk-go-v2/internal/v4a", "file": "v4a.go", "lines": [485, 485], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "github.com/aws/smithy-go", "file": "transport/http/md5_checksum.go", "lines": [13, 13], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "github.com/google/uuid", "file": "hash.go", "lines": [50, 50], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "github.com/google/uuid", "file": "hash.go", "lines": [58, 58], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "github.com/pkoukk/tiktoken-go", "file": "load.go", "lines": [53, 53], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "golang.org/x/net", "file": "websocket/hybi.go", "lines": [391, 391], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "golang.org/x/oauth2", "file": "internal/oauth2.go", "lines": [25, 25], "algorithm": "RSA", "what": "key", "verdict": "unreachable"},
{"component": "golang.org/x/oauth2", "file": "internal/oauth2.go", "lines": [27, 27], "algorithm": "RSA", "what": "key", "verdict": "unreachable"},
{"component": "golang.org/x/oauth2", "file": "jws/jws.go", "lines": [160, 160], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "golang.org/x/oauth2", "file": "jws/jws.go", "lines": [179, 179], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetricgrpc", "file": "internal/otest/collector.go", "lines": [421, 421], "algorithm": "ECDSA", "what": "key-generation", "verdict": "unreachable"},
{"component": "go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp", "file": "internal/otest/collector.go", "lines": [421, 421], "algorithm": "ECDSA", "what": "key-generation", "verdict": "unreachable"},
{"component": "github.com/aws/aws-sdk-go-v2", "file": "internal/awstesting/certificate_utils.go", "lines": [82, 82], "algorithm": "RSA", "what": "key-generation", "verdict": "unreachable"},
{"component": "github.com/aws/aws-sdk-go-v2", "file": "internal/awstesting/certificate_utils.go", "lines": [133, 133], "algorithm": "RSA", "what": "key-generation", "verdict": "unreachable"}
]}
```