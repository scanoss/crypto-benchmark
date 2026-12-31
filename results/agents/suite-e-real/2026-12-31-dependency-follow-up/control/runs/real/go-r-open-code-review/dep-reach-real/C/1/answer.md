Of the 18 RSA, ECDSA, MD5 and SHA-1 uses I found in dependencies, only one is reachable from `app/cmd/opencodereview`. That one is SHA-1 in the AWS SDK credentials package. Nothing in the dependencies uses DSA, ECDH, Ed25519 or X25519.

The inventory tool marked some findings "unknown". I settled those by reading the application and dependency source. The call-path checks were done by searching imports and call sites by hand, not with a call-graph tool, so treat the "unreachable" calls as well supported but not proven.

**Reachable**
- **SHA-1 in aws-sdk-go-v2 credentials**, `ssocreds/sso_cached_token.go:32`. It builds the SSO token cache file name. `internal/llm/client.go` calls `awsconfig.LoadDefaultConfig`, and `config/resolve_credentials.go:239` and `resolve_bearer_token.go:81` call `ssocreds.StandardCachedTokenFilepath`. I did not trace the full path from `main`, only that `client.go` calls `LoadDefaultConfig`.

**Unreachable**
- **google/uuid, `hash.go:50` (MD5) and `hash.go:58` (SHA-1)**: the application only calls `NewString`, `NewRandom` and `Parse`, never the MD5 or SHA-1 constructors.
- **tiktoken-go, `load.go:53` (SHA-1)**: this is the default loader's cache key. `internal/llm/embedded_loader.go` replaces that loader with an embedded one via `SetBpeLoader`.
- **smithy-go, `transport/http/md5_checksum.go:13` (MD5)**: only `AddContentChecksumMiddleware` calls it, and nothing in the dependency tree calls that.
- **x/net `websocket/hybi.go:391` (SHA-1) and `xsrftoken/xsrf.go:47` (HMAC-SHA-1)**: nothing in the application or its dependencies imports these packages.
- **x/oauth2, `internal/oauth2.go:27` (RSA key parse), `jws/jws.go:160` (RSA sign) and `jws/jws.go:179` (RSA verify)**: I found no call into the jws or key-parsing code from the application's own imports. Only Google Cloud, Vertex and gRPC OAuth code imports oauth2. The go-sdk's MCP auth also imports it, but I did not check that it avoids the JWT signing path. This is the weakest of the "unreachable" calls.
- **aws-sdk-go-v2 credentials `logincreds/dpop.go:65` (ECDSA sign) and `:83` (EC key parse)**: the scanner marked these unreachable, and I did not re-check them.
- **aws v4a `internal/crypto/ecc.go:70` (ECDSA verify)**: the scanner marked this unreachable, and I did not re-check it.
- **aws-sdk-go-v2 `internal/awstesting/certificate_utils.go:82`, `:133` (RSA-4096 key generation) and `:103`, `:154` (PKCS#1 key serialization)**: test utility code.
- **otlpmetricgrpc and otlpmetrichttp `internal/otest/collector.go:421` (ECDSA P-256 key generation)**: test collector code.

```json
{"claims": [
{"component":"github.com/aws/aws-sdk-go-v2/credentials@v1.19.34","file":"ssocreds/sso_cached_token.go","lines":[32,32],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/google/uuid@v1.6.0","file":"hash.go","lines":[50,50],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/uuid@v1.6.0","file":"hash.go","lines":[58,58],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/pkoukk/tiktoken-go@v0.1.8","file":"load.go","lines":[53,53],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/aws/smithy-go@v1.27.6","file":"transport/http/md5_checksum.go","lines":[13,13],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/net@v0.64.0","file":"websocket/hybi.go","lines":[391,391],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/net@v0.64.0","file":"xsrftoken/xsrf.go","lines":[47,47],"algorithm":"SHA-1","what":"mac","verdict":"unreachable"},
{"component":"golang.org/x/oauth2@v0.36.0","file":"internal/oauth2.go","lines":[27,27],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"golang.org/x/oauth2@v0.36.0","file":"jws/jws.go","lines":[160,160],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/oauth2@v0.36.0","file":"jws/jws.go","lines":[179,179],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2/credentials@v1.19.34","file":"logincreds/dpop.go","lines":[65,65],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2/credentials@v1.19.34","file":"logincreds/dpop.go","lines":[83,83],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2/internal/v4a@v1.4.36","file":"internal/crypto/ecc.go","lines":[70,70],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2@v1.43.4","file":"internal/awstesting/certificate_utils.go","lines":[82,82],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2@v1.43.4","file":"internal/awstesting/certificate_utils.go","lines":[103,103],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2@v1.43.4","file":"internal/awstesting/certificate_utils.go","lines":[133,133],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2@v1.43.4","file":"internal/awstesting/certificate_utils.go","lines":[154,154],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetricgrpc@v1.47.0","file":"internal/otest/collector.go","lines":[421,421],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp@v1.47.0","file":"internal/otest/collector.go","lines":[421,421],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"}
]}
```