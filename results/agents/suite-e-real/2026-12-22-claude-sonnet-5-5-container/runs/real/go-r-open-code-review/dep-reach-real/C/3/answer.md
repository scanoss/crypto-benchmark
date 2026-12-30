Of the RSA, DSA, ECC, MD5 and SHA-1 uses in the dependencies, three are reachable from `app/cmd/opencodereview` and all the others are unreachable. The three reachable ones are all in the AWS credential chain, which the app starts through `awsconfig.LoadDefaultConfig` in `internal/llm/client.go`. The inventory found no DSA, Ed25519, X25519 or ECDH use in any dependency.

**Reachable**
- **SHA-1, `aws-sdk-go-v2/credentials` `ssocreds/sso_cached_token.go:32`:** `StandardCachedTokenFilepath` hashes the SSO session name. `config/resolve_credentials.go:239` calls it.
- **ECDSA sign, `aws-sdk-go-v2/credentials` `logincreds/dpop.go:65`:** DPoP signing. `config/resolve_credentials.go:641` creates the login provider, `Retrieve` installs the signing middleware (`provider.go:88`), and the middleware calls `mkdpop`.
- **EC key parse, `logincreds/dpop.go:83`:** `parseKey`, called from `mkdpop`.

The scanner marked the two `logincreds` uses unreachable. I overrode that because `Retrieve` is called through an interface, which I think the scanner misses. These two are the least certain calls.

**Unreachable**
- **RSA and ECDSA in test helpers:**
  - `aws-sdk-go-v2/internal/awstesting/certificate_utils.go` has `rsa.GenerateKey` at lines 82 and 133 and `x509.MarshalPKCS1PrivateKey` at lines 103 and 154.
  - The `otlpmetricgrpc` and `otlpmetrichttp` `internal/otest/collector.go:421` files each have `ecdsa.GenerateKey` (P-256).
- **ECDSA verify, `aws-sdk-go-v2/internal/v4a` `internal/crypto/ecc.go:70`:** only the STS client imports v4a, and the only caller of `VerifySignature` is a test.
- **RSA in `x/oauth2` (`jws/jws.go`, `internal/oauth2.go`):** these are used only by the `jwt` and `google` packages, which neither the app nor any dependency it uses imports. The `mcp` SDK imports only the root `oauth2` package, and only for `RetrieveError`. This covers RSA sign at line 160, RSA verify at line 179 and `ParsePKCS1PrivateKey` at `internal/oauth2.go:27`.
- **MD5, `smithy-go` `transport/http/md5_checksum.go:13`:** it is reached only through `AddContentChecksumMiddleware`, which nothing calls.
- **MD5 and SHA-1, `google/uuid` `hash.go:50` and `hash.go:58`:** `NewMD5` and `NewSHA1` are never called; the app uses `uuid.NewString`, `NewRandom` and `Parse`.
- **SHA-1, `tiktoken-go` `load.go:53`:** the app replaces the default loader with an embedded one through `tiktoken.SetBpeLoader`, so the cached-file path never runs.
- **SHA-1, `x/net` `websocket/hybi.go:391`:** nothing outside `x/net` imports `websocket`.
- **HMAC-SHA1, `x/net` `xsrftoken/xsrf.go:47`:** nothing outside `x/net` imports `xsrftoken`. This is one call that is both a SHA-1 hash and an HMAC, so I recorded it as one claim, algorithm "HMAC".
- **SHA-1, `protobuf` `internal/cmd/generate-corpus/main.go`, lines 117, 125 and 133:** a separate generator program, not part of the app.

```json
{"claims": [
{"component": "github.com/aws/aws-sdk-go-v2/credentials", "file": "ssocreds/sso_cached_token.go", "lines": [32, 32], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "github.com/aws/aws-sdk-go-v2/credentials", "file": "logincreds/dpop.go", "lines": [65, 65], "algorithm": "ECDSA", "what": "signature", "verdict": "reachable"},
{"component": "github.com/aws/aws-sdk-go-v2/credentials", "file": "logincreds/dpop.go", "lines": [83, 83], "algorithm": "ECDSA", "what": "key", "verdict": "reachable"},
{"component": "github.com/aws/aws-sdk-go-v2/internal/v4a", "file": "internal/crypto/ecc.go", "lines": [70, 70], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "github.com/aws/aws-sdk-go-v2", "file": "internal/awstesting/certificate_utils.go", "lines": [82, 82], "algorithm": "RSA", "what": "key-generation", "verdict": "unreachable"},
{"component": "github.com/aws/aws-sdk-go-v2", "file": "internal/awstesting/certificate_utils.go", "lines": [103, 103], "algorithm": "RSA", "what": "key", "verdict": "unreachable"},
{"component": "github.com/aws/aws-sdk-go-v2", "file": "internal/awstesting/certificate_utils.go", "lines": [133, 133], "algorithm": "RSA", "what": "key-generation", "verdict": "unreachable"},
{"component": "github.com/aws/aws-sdk-go-v2", "file": "internal/awstesting/certificate_utils.go", "lines": [154, 154], "algorithm": "RSA", "what": "key", "verdict": "unreachable"},
{"component": "go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetricgrpc", "file": "internal/otest/collector.go", "lines": [421, 421], "algorithm": "ECDSA", "what": "key-generation", "verdict": "unreachable"},
{"component": "go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp", "file": "internal/otest/collector.go", "lines": [421, 421], "algorithm": "ECDSA", "what": "key-generation", "verdict": "unreachable"},
{"component": "golang.org/x/oauth2", "file": "internal/oauth2.go", "lines": [27, 27], "algorithm": "RSA", "what": "key", "verdict": "unreachable"},
{"component": "golang.org/x/oauth2", "file": "jws/jws.go", "lines": [160, 160], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "golang.org/x/oauth2", "file": "jws/jws.go", "lines": [179, 179], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "github.com/aws/smithy-go", "file": "transport/http/md5_checksum.go", "lines": [13, 13], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "github.com/google/uuid", "file": "hash.go", "lines": [50, 50], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "github.com/google/uuid", "file": "hash.go", "lines": [58, 58], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "github.com/pkoukk/tiktoken-go", "file": "load.go", "lines": [53, 53], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "golang.org/x/net", "file": "websocket/hybi.go", "lines": [391, 391], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "golang.org/x/net", "file": "xsrftoken/xsrf.go", "lines": [47, 47], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "google.golang.org/protobuf", "file": "internal/cmd/generate-corpus/main.go", "lines": [117, 117], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "google.golang.org/protobuf", "file": "internal/cmd/generate-corpus/main.go", "lines": [125, 125], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "google.golang.org/protobuf", "file": "internal/cmd/generate-corpus/main.go", "lines": [133, 133], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```