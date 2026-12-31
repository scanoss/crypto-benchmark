Within the dependencies, one of the in-scope uses is reachable from `app/cmd/opencodereview`: the SHA-1 hash in the AWS SSO token cache path. All the others are unreachable.

I took the scanner's reachability flag where it gave one. For the findings it marked "unknown", I checked the application's imports and the dependency source myself.

**Reachable**
- **SHA-1, `ssocreds/sso_cached_token.go:32`** (aws-sdk-go-v2/credentials). The application's `internal/llm/client.go` calls `awsconfig.LoadDefaultConfig`. That reaches `resolve_credentials.go:239` and `resolve_bearer_token.go:81` in the aws config package. Both call `ssocreds.StandardCachedTokenFilepath`, which hashes the session key with SHA-1. This rests on reading the source, not on a full call-graph trace.

**Unreachable**
- **RSA, `x/oauth2` `jws/jws.go:160` (sign) and `:179` (verify).** The application never imports oauth2 directly. The only route is the Google service-account JWT path (`google/jwt.go` calling `jws.Encode`). The Anthropic Vertex and Google Cloud auth packages, and the MCP OAuth code, import oauth2, but the application imports none of those entry points.
- **RSA key parsing, `x/oauth2` `internal/oauth2.go:27`.** `ParseKey` is only called from the Google/JWT service-account path.
- **RSA key generation, `aws-sdk-go-v2/internal/awstesting/certificate_utils.go:82` and `:133`.** These are in test utilities.
- **ECDSA, `aws-sdk-go-v2/credentials/logincreds/dpop.go:65`.** This is the DPoP signer, in the login-credentials package, which the aws config package only calls for a configured login session.
- **ECDSA, `aws-sdk-go-v2/internal/v4a/internal/crypto/ecc.go:70`.** This is the SigV4a verify.
- **ECDSA key generation, `otlpmetricgrpc` and `otlpmetrichttp` `internal/otest/collector.go:421`.** These are test collectors.
- **MD5, `google/uuid hash.go:50`.** This is `NewMD5`, which the application never calls.
- **SHA-1, `google/uuid hash.go:58`.** This is `NewSHA1`, also never called.
- **MD5, `aws/smithy-go transport/http/md5_checksum.go:13`.** It is only used by the optional S3 content-MD5 middleware, which nothing the application uses installs.
- **SHA-1, `pkoukk/tiktoken-go load.go:53`.** This is the default file-cache loader. The application replaces it with its own loader through `SetBpeLoader`.
- **SHA-1 and HMAC-SHA1, `x/net` `websocket/hybi.go:391` and `xsrftoken/xsrf.go:47`.** The application and its dependencies don't import these packages.
- **SHA-1, `protobuf` `internal/cmd/generate-corpus/main.go:117`, `:125` and `:133`.** This is a separate command, not part of the application.

The scanner found no DSA, ECDH, Ed25519 or X25519 uses in the dependencies. The application's own RSA verification in `internal/chatgptauth/jwt.go` is out of scope.

```json
{"claims": [
{"component": "github.com/aws/aws-sdk-go-v2/credentials@v1.19.34", "file": "ssocreds/sso_cached_token.go", "lines": [32, 32], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "golang.org/x/oauth2@v0.36.0", "file": "jws/jws.go", "lines": [160, 160], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "golang.org/x/oauth2@v0.36.0", "file": "jws/jws.go", "lines": [179, 179], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "golang.org/x/oauth2@v0.36.0", "file": "internal/oauth2.go", "lines": [27, 27], "algorithm": "RSA", "what": "key", "verdict": "unreachable"},
{"component": "github.com/aws/aws-sdk-go-v2@v1.43.4", "file": "internal/awstesting/certificate_utils.go", "lines": [82, 82], "algorithm": "RSA", "what": "key-generation", "verdict": "unreachable"},
{"component": "github.com/aws/aws-sdk-go-v2@v1.43.4", "file": "internal/awstesting/certificate_utils.go", "lines": [133, 133], "algorithm": "RSA", "what": "key-generation", "verdict": "unreachable"},
{"component": "github.com/aws/aws-sdk-go-v2/credentials@v1.19.34", "file": "logincreds/dpop.go", "lines": [65, 65], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "github.com/aws/aws-sdk-go-v2/internal/v4a@v1.4.36", "file": "internal/crypto/ecc.go", "lines": [70, 70], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetricgrpc@v1.47.0", "file": "internal/otest/collector.go", "lines": [421, 421], "algorithm": "ECDSA", "what": "key-generation", "verdict": "unreachable"},
{"component": "go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp@v1.47.0", "file": "internal/otest/collector.go", "lines": [421, 421], "algorithm": "ECDSA", "what": "key-generation", "verdict": "unreachable"},
{"component": "github.com/google/uuid@v1.6.0", "file": "hash.go", "lines": [50, 50], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "github.com/google/uuid@v1.6.0", "file": "hash.go", "lines": [58, 58], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "github.com/aws/smithy-go@v1.27.6", "file": "transport/http/md5_checksum.go", "lines": [13, 13], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "github.com/pkoukk/tiktoken-go@v0.1.8", "file": "load.go", "lines": [53, 53], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "golang.org/x/net@v0.64.0", "file": "websocket/hybi.go", "lines": [391, 391], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "golang.org/x/net@v0.64.0", "file": "xsrftoken/xsrf.go", "lines": [47, 47], "algorithm": "SHA-1", "what": "mac", "verdict": "unreachable"},
{"component": "google.golang.org/protobuf@v1.36.12", "file": "internal/cmd/generate-corpus/main.go", "lines": [117, 117], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "google.golang.org/protobuf@v1.36.12", "file": "internal/cmd/generate-corpus/main.go", "lines": [125, 125], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "google.golang.org/protobuf@v1.36.12", "file": "internal/cmd/generate-corpus/main.go", "lines": [133, 133], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```