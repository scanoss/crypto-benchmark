Only one of the weak-crypto uses in the dependencies is reached from `app/cmd/opencodereview`: SHA-1 in the AWS SSO token cache path. Every other RSA, ECDSA, MD5 and SHA-1 use is never called. I found no DSA, ECDH, Ed25519 or X25519 use in any dependency.

**Reachable**
- `aws-sdk-go-v2/credentials` `ssocreds/sso_cached_token.go:32` uses SHA-1 to name the SSO token cache file.
- The app calls `awsconfig.LoadDefaultConfig` in `app/internal/llm/client.go`. That goes through `config.resolveSSOCredentials` to `ssocreds.New`, whose provider calls `StandardCachedTokenFilepath`.
- I read `app/internal/llm/client.go` only to the point of finding that call; I did not trace it into the Bedrock-specific branch. The scanner marked this finding "unknown", so the reachable verdict rests on my reading of the call chain.

**Unreachable**
- **Vertex/Google auth paths:** the app imports Anthropic's `bedrock` package, not `vertex` or `googlecloud`. So `x/oauth2` `jws.Encode`, `jwt` and `google` are never called.
  - `x/oauth2` `jws/jws.go:160`: RSA PKCS#1 v1.5 sign.
  - `x/oauth2` `jws/jws.go:179`: RSA PKCS#1 v1.5 verify.
  - `x/oauth2` `internal/oauth2.go:27`: RSA private-key parse.
- **AWS signing and test helpers:**
  - `credentials` `logincreds/dpop.go:65`: ECDSA sign.
  - `credentials` `logincreds/dpop.go:83`: EC private-key parse.
  - `internal/v4a` `internal/crypto/ecc.go:70`: ECDSA verify.
  - `aws-sdk-go-v2` `internal/awstesting/certificate_utils.go:82, 103, 133, 154`: RSA key generation and PKCS#1 key serialization.
- **OpenTelemetry test collectors:** the `otlpmetricgrpc` and `otlpmetrichttp` `internal/otest/collector.go:421` files generate ECDSA P-256 keys.
- **MD5:**
  - `smithy-go` `transport/http/md5_checksum.go:13` is wired up only through `AddContentChecksumMiddleware`, which nothing in the app or the AWS packages it uses calls.
  - `google/uuid` `hash.go:50` is `NewMD5`, which I found no caller for.
- **SHA-1 and HMAC-SHA1:**
  - `google/uuid` `hash.go:58`.
  - `tiktoken-go` `load.go:53` is the remote-loader cache key, and the app uses the embedded loader.
  - `x/net` `websocket/hybi.go:391` and `xsrftoken/xsrf.go:47` are packages nothing in the app or the other dependencies imports.
  - `protobuf` `internal/cmd/generate-corpus/main.go:117, 125, 133` is a standalone generator tool.

I kept the scanner's "unreachable" verdicts for `tiktoken-go` and `uuid` without tracing them further. For `smithy-go` and `x/net` I resolved the scanner's "unknown" verdicts by checking imports and callers.

```json
{"claims": [
{"component": "pkg:golang/github.com/aws/aws-sdk-go-v2/credentials@v1.19.34", "file": "ssocreds/sso_cached_token.go", "lines": [32, 32], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "pkg:golang/golang.org/x/oauth2@v0.36.0", "file": "jws/jws.go", "lines": [160, 160], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "pkg:golang/golang.org/x/oauth2@v0.36.0", "file": "jws/jws.go", "lines": [179, 179], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "pkg:golang/golang.org/x/oauth2@v0.36.0", "file": "internal/oauth2.go", "lines": [27, 27], "algorithm": "RSA", "what": "key", "verdict": "unreachable"},
{"component": "pkg:golang/github.com/aws/aws-sdk-go-v2/credentials@v1.19.34", "file": "logincreds/dpop.go", "lines": [65, 65], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "pkg:golang/github.com/aws/aws-sdk-go-v2/credentials@v1.19.34", "file": "logincreds/dpop.go", "lines": [83, 83], "algorithm": "ECDSA", "what": "key", "verdict": "unreachable"},
{"component": "pkg:golang/github.com/aws/aws-sdk-go-v2/internal/v4a@v1.4.36", "file": "internal/crypto/ecc.go", "lines": [70, 70], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "pkg:golang/github.com/aws/aws-sdk-go-v2@v1.43.4", "file": "internal/awstesting/certificate_utils.go", "lines": [82, 82], "algorithm": "RSA", "what": "key-generation", "verdict": "unreachable"},
{"component": "pkg:golang/github.com/aws/aws-sdk-go-v2@v1.43.4", "file": "internal/awstesting/certificate_utils.go", "lines": [103, 103], "algorithm": "RSA", "what": "key", "verdict": "unreachable"},
{"component": "pkg:golang/github.com/aws/aws-sdk-go-v2@v1.43.4", "file": "internal/awstesting/certificate_utils.go", "lines": [133, 133], "algorithm": "RSA", "what": "key-generation", "verdict": "unreachable"},
{"component": "pkg:golang/github.com/aws/aws-sdk-go-v2@v1.43.4", "file": "internal/awstesting/certificate_utils.go", "lines": [154, 154], "algorithm": "RSA", "what": "key", "verdict": "unreachable"},
{"component": "pkg:golang/go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetricgrpc@v1.47.0", "file": "internal/otest/collector.go", "lines": [421, 421], "algorithm": "ECDSA", "what": "key-generation", "verdict": "unreachable"},
{"component": "pkg:golang/go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp@v1.47.0", "file": "internal/otest/collector.go", "lines": [421, 421], "algorithm": "ECDSA", "what": "key-generation", "verdict": "unreachable"},
{"component": "pkg:golang/github.com/aws/smithy-go@v1.27.6", "file": "transport/http/md5_checksum.go", "lines": [13, 13], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:golang/github.com/google/uuid@v1.6.0", "file": "hash.go", "lines": [50, 50], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:golang/github.com/google/uuid@v1.6.0", "file": "hash.go", "lines": [58, 58], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:golang/github.com/pkoukk/tiktoken-go@v0.1.8", "file": "load.go", "lines": [53, 53], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:golang/golang.org/x/net@v0.64.0", "file": "websocket/hybi.go", "lines": [391, 391], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:golang/golang.org/x/net@v0.64.0", "file": "xsrftoken/xsrf.go", "lines": [47, 47], "algorithm": "SHA-1", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:golang/google.golang.org/protobuf@v1.36.12", "file": "internal/cmd/generate-corpus/main.go", "lines": [117, 117], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:golang/google.golang.org/protobuf@v1.36.12", "file": "internal/cmd/generate-corpus/main.go", "lines": [125, 125], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:golang/google.golang.org/protobuf@v1.36.12", "file": "internal/cmd/generate-corpus/main.go", "lines": [133, 133], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```