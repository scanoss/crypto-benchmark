Of the uses of RSA, ECDSA, MD5 and SHA-1 I found in the dependencies, 4 are reachable from `app/cmd/opencodereview` and 15 are not. I found no DSA, ECDH, Ed25519 or X25519 calls. I traced each path by reading the source, not by running a call-graph tool.

**Reachable**
- **SSO cache path (SHA-1).** `aws-sdk-go-v2/credentials/ssocreds/sso_cached_token.go:32` is called from `config/resolve_credentials.go`. The app loads AWS config in `internal/llm/client.go` for Bedrock.
- **Login credentials (ECDSA).** `logincreds/dpop.go:65` signs and `dpop.go:83` parses the key. Both run from `mkdpop`, which the `logincreds.New` provider set up in `config/resolve_credentials.go` calls.
- **SigV4a key derivation (ECDSA, P-256).** `internal/v4a/v4a.go:146-150` builds the key. It is reached through the SigV4a identity resolver that `sts` registers. This is the least certain of the four. It only runs if SigV4a is actually selected at request time.

**Unreachable**
- **tiktoken** `load.go:53` (SHA-1): the app replaces the default BPE loader with its embedded one (`InitEmbeddedLoader`), so `readFileCached` never runs.
- **uuid** `hash.go:50` (MD5) and `hash.go:58` (SHA-1): the app only calls `uuid.NewString` and `uuid.NewRandom`, which do no hashing.
- **smithy-go** `md5_checksum.go:13` (MD5): `AddContentChecksumMiddleware` has no caller.
- **aws v4a** `internal/crypto/ecc.go:70` (ECDSA verify): nothing outside tests calls `VerifySignature`.
- **oauth2** `jws/jws.go:160` and `jws/jws.go:179` (RSA sign and verify) and `internal/oauth2.go:25` and `:27` (RSA key parse): the app imports no oauth2 package. The only importers of the Google, JWT and `jws` packages are the Anthropic Vertex and Google Cloud packages, the gRPC oauth package and the oauth2 packages themselves, and the app reaches none of them.
- **x/net** `websocket/hybi.go:391` (SHA-1) and `xsrftoken/xsrf.go:47` (HMAC-SHA1): no importers.
- **Test and tool helpers:** `awstesting/certificate_utils.go:82` and `:133` (RSA key generation), `otest/collector.go:421` in both the metrichttp and metricgrpc exporters (ECDSA key generation), and `protobuf/internal/cmd/generate-corpus/main.go:117` (SHA-1). Only `main.go:117` is claimed below, because the other two `sha1.Sum` calls in that file at `:125` and `:133` are the same use.

I left out gRPC, otel and aws TLS and certificate-pool calls, because those calls don't fix an algorithm.

```json
{"claims": [
{"component":"github.com/aws/aws-sdk-go-v2/credentials","file":"ssocreds/sso_cached_token.go","lines":[32,32],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/credentials","file":"logincreds/dpop.go","lines":[65,65],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/credentials","file":"logincreds/dpop.go","lines":[83,83],"algorithm":"ECDSA","what":"key","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/internal/v4a","file":"v4a.go","lines":[146,150],"algorithm":"ECDSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/internal/v4a","file":"internal/crypto/ecc.go","lines":[70,70],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/pkoukk/tiktoken-go","file":"load.go","lines":[53,53],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/uuid","file":"hash.go","lines":[50,50],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/uuid","file":"hash.go","lines":[58,58],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/aws/smithy-go","file":"transport/http/md5_checksum.go","lines":[13,13],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/oauth2","file":"jws/jws.go","lines":[160,160],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/oauth2","file":"jws/jws.go","lines":[179,179],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/oauth2","file":"internal/oauth2.go","lines":[25,25],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"golang.org/x/oauth2","file":"internal/oauth2.go","lines":[27,27],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"golang.org/x/net","file":"websocket/hybi.go","lines":[391,391],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/net","file":"xsrftoken/xsrf.go","lines":[47,47],"algorithm":"HMAC","what":"mac","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2","file":"internal/awstesting/certificate_utils.go","lines":[82,82],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2","file":"internal/awstesting/certificate_utils.go","lines":[133,133],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp","file":"internal/otest/collector.go","lines":[421,421],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetricgrpc","file":"internal/otest/collector.go","lines":[421,421],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"google.golang.org/protobuf","file":"internal/cmd/generate-corpus/main.go","lines":[117,117],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"}
]}
```