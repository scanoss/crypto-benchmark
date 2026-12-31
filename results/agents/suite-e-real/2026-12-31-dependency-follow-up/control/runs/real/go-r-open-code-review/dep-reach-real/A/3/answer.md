Seven uses sit on a call path from `app/cmd/opencodereview`, and eleven never do. I couldn't run `go list` because there's no Go toolchain here. I traced reachability by reading imports and call sites, so treat it as a manual call-graph reading.

**Reachable**
- **`credentials/logincreds/dpop.go` (aws-sdk-go-v2/credentials):** it parses an EC private key at line 83 and signs with ECDSA at line 65. The path is `config.LoadDefaultConfig`, then `resolve_credentials.go` (`logincreds.New`), then `mkdpop`.
- **`credentials/ssocreds/sso_cached_token.go` (aws-sdk-go-v2/credentials):** it computes SHA-1 at line 32 to build the cache file name. `config/resolve_bearer_token.go` calls it through `ssocreds.StandardCachedTokenFilepath`.
- **`internal/v4a/v4a.go` (aws-sdk-go-v2/internal/v4a):** the sts client registers the sigv4a signer when it is built. That makes the P-256 curve (line 60), the key derivation (lines 146–149) and the ECDSA signing (line 485) reachable. This is a static, interface-dispatch reading. The sigv4a scheme may never be selected at runtime for STS.

**Unreachable**
- **`load.go:53` (tiktoken-go):** SHA-1 for the cache key. The app's `init()` in `internal/llm/embedded_loader.go` replaces the loader with an embedded one, so this default network loader is never called.
- **`hash.go:50` and `hash.go:58` (google/uuid):** `NewMD5` and `NewSHA1`. The app only calls `uuid.NewString`, `NewRandom` and `Parse`.
- **`md5_checksum.go:13` (smithy-go):** MD5. Nothing outside the middleware's own file adds the content-checksum middleware.
- **`internal/crypto/ecc.go:70` (aws-sdk-go-v2/internal/v4a):** ECDSA verify. Nothing outside tests calls it.
- **`jws/jws.go:160` and `jws/jws.go:179` (x/oauth2):** RSA sign and verify. Only the `jwt` and `google` packages use `jws`, and the app's dependencies that import `google` (anthropic `vertex`/`googlecloud`) are not on the app's path. The app imports only the anthropic `bedrock` and `option` packages.
- **`internal/oauth2.go:25` and `internal/oauth2.go:27` (x/oauth2):** RSA and EC private key parsing. Only the unreachable `jws`/`jwt`/`google` code calls these.
- **`xsrftoken/xsrf.go:47` (x/net):** HMAC-SHA1. Nothing imports it.
- **`websocket/hybi.go:391` (x/net):** SHA-1 for the WebSocket handshake. Nothing outside x/net imports `websocket`.
- **`bundle.go:164` and `handshake_info.go:219` (grpc):** x509 certificate parsing. They are in the xDS code, which the OpenTelemetry gRPC exporters don't import.

I left out the TLS setup in grpc, the OpenTelemetry exporters and x/net, because the question lists no TLS algorithm. The `x/sys` hits for `rsa` are a variable name for a socket address, not RSA.

```json
{"claims": [
{"component": "github.com/aws/aws-sdk-go-v2/credentials", "file": "logincreds/dpop.go", "lines": [65, 65], "algorithm": "ECDSA", "what": "signature", "verdict": "reachable"},
{"component": "github.com/aws/aws-sdk-go-v2/credentials", "file": "logincreds/dpop.go", "lines": [83, 83], "algorithm": "ECDSA", "what": "key", "verdict": "reachable"},
{"component": "github.com/aws/aws-sdk-go-v2/credentials", "file": "ssocreds/sso_cached_token.go", "lines": [32, 32], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "github.com/aws/aws-sdk-go-v2/internal/v4a", "file": "v4a.go", "lines": [60, 60], "algorithm": "ECDSA", "what": "key", "verdict": "reachable"},
{"component": "github.com/aws/aws-sdk-go-v2/internal/v4a", "file": "v4a.go", "lines": [146, 149], "algorithm": "ECDSA", "what": "key-generation", "verdict": "reachable"},
{"component": "github.com/aws/aws-sdk-go-v2/internal/v4a", "file": "v4a.go", "lines": [485, 485], "algorithm": "ECDSA", "what": "signature", "verdict": "reachable"},
{"component": "github.com/aws/aws-sdk-go-v2/internal/v4a", "file": "internal/crypto/ecc.go", "lines": [70, 70], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "github.com/pkoukk/tiktoken-go", "file": "load.go", "lines": [53, 53], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "github.com/google/uuid", "file": "hash.go", "lines": [50, 50], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "github.com/google/uuid", "file": "hash.go", "lines": [58, 58], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "github.com/aws/smithy-go", "file": "transport/http/md5_checksum.go", "lines": [13, 13], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "golang.org/x/oauth2", "file": "jws/jws.go", "lines": [160, 160], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "golang.org/x/oauth2", "file": "jws/jws.go", "lines": [179, 179], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "golang.org/x/oauth2", "file": "internal/oauth2.go", "lines": [25, 25], "algorithm": "unknown", "what": "key", "verdict": "unreachable"},
{"component": "golang.org/x/oauth2", "file": "internal/oauth2.go", "lines": [27, 27], "algorithm": "RSA", "what": "key", "verdict": "unreachable"},
{"component": "golang.org/x/net", "file": "xsrftoken/xsrf.go", "lines": [47, 47], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "golang.org/x/net", "file": "websocket/hybi.go", "lines": [391, 391], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "google.golang.org/grpc", "file": "internal/xds/bootstrap/tlscreds/bundle.go", "lines": [164, 164], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "google.golang.org/grpc", "file": "internal/credentials/xds/handshake_info.go", "lines": [219, 219], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"}
]}
```