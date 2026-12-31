Of the deps' uses of RSA, ECDSA, SHA-1 and MD5 that I found, two are reachable from `app/cmd/opencodereview`, and the rest are not. I found no DSA, ECDH, Ed25519 or X25519 calls in the dependencies. I traced each use by reading source: imports, callers, and which functions the app actually calls. I didn't run a call-graph tool, so the paths below come from reading code.

**Reachable**
- **`aws-sdk-go-v2/credentials/logincreds/dpop.go:65`** is an ECDSA (P-256) signature. The app calls `awsconfig.LoadDefaultConfig`, which reaches `logincreds.New`. Its `Retrieve` path adds `addSignDPOP`, which calls `mkdpop` and then `ecdsa.Sign`. Line 83 in the same file, `x509.ParseECPrivateKey`, is on the same path and parses the EC key.
- **`aws-sdk-go-v2/credentials/ssocreds/sso_cached_token.go:32`** is a SHA-1 hash that derives the token cache filename. `config/resolve_credentials.go:239` calls `ssocreds.StandardCachedTokenFilepath`. The same config code also calls the login equivalent at line 635.

**Unreachable**
- **`google/uuid` `hash.go:50` (MD5) and `:58` (SHA-1):** The app only calls `uuid.NewRandom`, `NewString` and `Parse`. Nothing calls `NewMD5` or `NewSHA1`.
- **`tiktoken-go/load.go:53` (SHA-1):** This sits in `readFileCached`, the default network loader. The app replaces it with an embedded loader through `SetBpeLoader`, so it never runs.
- **`smithy-go/transport/http/md5_checksum.go:13` (MD5):** Only `AddContentChecksumMiddleware` reaches it, and nothing calls that.
- **`aws-sdk-go-v2/internal/v4a/internal/crypto/ecc.go:70` (ECDSA verify):** `VerifySignature` has no non-test callers. The STS client does import `v4a`, but only for its signer wiring.
- **`x/oauth2/jws/jws.go:160` (RSA sign) and `:179` (RSA verify):** Only `oauth2/google` and `oauth2/jwt` import `jws`. The app's dependencies don't import those two packages. The MCP SDK uses core `oauth2` and `clientcredentials` only.
- **`x/net/xsrftoken/xsrf.go:47` (HMAC-SHA1) and `x/net/websocket/hybi.go:391` (SHA-1):** No package in the build imports them.
- **`grpc` `handshake_info.go:219` and `tlscreds/bundle.go:164` (certificate parsing, `x509.ParseCertificate`):** These are in the xDS credentials code. The OTLP gRPC exporters don't pull in xDS.
- **`awstesting/certificate_utils.go:82` and `:133` (RSA key generation):** Test-support code.
- **`otlpmetricgrpc` and `otlpmetrichttp` `internal/otest/collector.go:421` (ECDSA P-256 key generation):** Test-support code.
- **`protobuf/internal/cmd/generate-corpus/main.go:117`, `:125` and `:133` (SHA-1):** A standalone generator program.

```json
{"claims": [
{"component": "github.com/aws/aws-sdk-go-v2/credentials", "file": "logincreds/dpop.go", "lines": [65, 65], "algorithm": "ECDSA", "what": "signature", "verdict": "reachable"},
{"component": "github.com/aws/aws-sdk-go-v2/credentials", "file": "logincreds/dpop.go", "lines": [83, 83], "algorithm": "ECDSA", "what": "key", "verdict": "reachable"},
{"component": "github.com/aws/aws-sdk-go-v2/credentials", "file": "ssocreds/sso_cached_token.go", "lines": [32, 32], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "github.com/google/uuid", "file": "hash.go", "lines": [50, 50], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "github.com/google/uuid", "file": "hash.go", "lines": [58, 58], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "github.com/pkoukk/tiktoken-go", "file": "load.go", "lines": [53, 53], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "github.com/aws/smithy-go", "file": "transport/http/md5_checksum.go", "lines": [13, 13], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "github.com/aws/aws-sdk-go-v2/internal/v4a", "file": "internal/crypto/ecc.go", "lines": [70, 70], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "golang.org/x/oauth2", "file": "jws/jws.go", "lines": [160, 160], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "golang.org/x/oauth2", "file": "jws/jws.go", "lines": [179, 179], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "golang.org/x/net", "file": "xsrftoken/xsrf.go", "lines": [47, 47], "algorithm": "SHA-1", "what": "mac", "verdict": "unreachable"},
{"component": "golang.org/x/net", "file": "websocket/hybi.go", "lines": [391, 391], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "google.golang.org/grpc", "file": "internal/credentials/xds/handshake_info.go", "lines": [219, 219], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "google.golang.org/grpc", "file": "internal/xds/bootstrap/tlscreds/bundle.go", "lines": [164, 164], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "github.com/aws/aws-sdk-go-v2", "file": "internal/awstesting/certificate_utils.go", "lines": [82, 82], "algorithm": "RSA", "what": "key-generation", "verdict": "unreachable"},
{"component": "github.com/aws/aws-sdk-go-v2", "file": "internal/awstesting/certificate_utils.go", "lines": [133, 133], "algorithm": "RSA", "what": "key-generation", "verdict": "unreachable"},
{"component": "go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetricgrpc", "file": "internal/otest/collector.go", "lines": [421, 421], "algorithm": "ECDSA", "what": "key-generation", "verdict": "unreachable"},
{"component": "go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp", "file": "internal/otest/collector.go", "lines": [421, 421], "algorithm": "ECDSA", "what": "key-generation", "verdict": "unreachable"},
{"component": "google.golang.org/protobuf", "file": "internal/cmd/generate-corpus/main.go", "lines": [117, 117], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "google.golang.org/protobuf", "file": "internal/cmd/generate-corpus/main.go", "lines": [125, 125], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "google.golang.org/protobuf", "file": "internal/cmd/generate-corpus/main.go", "lines": [133, 133], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```