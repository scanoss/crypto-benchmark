Three of the in-scope uses are reachable from `app/cmd/opencodereview`. The other 15 are not. The reachable calls sit in the Bedrock path of the Anthropic SDK and in the tiktoken tokenizer. I read the scanner's inventory and spot-checked the "unknown" and disputed findings in source. I did not build a full call graph.

**Reachable**
- **`aws-sdk-go-v2/credentials` `ssocreds/sso_cached_token.go:32` (SHA-1):** the app's `internal/llm/client.go` imports the Anthropic SDK's `bedrock` package. The AWS `config` package then calls `ssocreds.StandardCachedTokenFilepath` from `resolve_credentials.go:239` and `resolve_bearer_token.go:81`.
- **`logincreds/dpop.go:65` (ECDSA sign) and `:83` (EC private key parse):** `config` `resolve_credentials.go` builds a `logincreds` provider. That provider adds the DPoP signing middleware at `provider.go:88`. The scanner marked these "unreachable", but the call goes through an interface and middleware, which I think its static analysis missed. This is the least certain claim. The inventory has this EC key parse (`x509.ParseECPrivateKey`) as a key finding.
- **`pkoukk/tiktoken-go` `load.go:53` (SHA-1):** `internal/llm/client.go:547` calls `tiktoken.GetEncoding`, which loads the vocabulary file through this cache-key hash.

**Unreachable**
- **`oauth2` `jws/jws.go:160` (RSA sign) and `:179` (RSA verify), and `internal/oauth2.go:27` (RSA key parse):** only the Anthropic SDK's `googlecloud` package uses oauth2, and the app does not import it.
- **`v4a` `internal/crypto/ecc.go:70` (ECDSA verify):** the scanner found no path to it, and I did not check it myself.
- **`aws-sdk-go-v2` `internal/awstesting/certificate_utils.go`:** RSA-4096 key generation at lines 82 and 133, and PKCS#1 key marshalling at lines 103 and 154. This is test-support code.
- **otel `otlpmetricgrpc` and `otlpmetrichttp` `internal/otest/collector.go:421` (ECDSA P-256 key generation):** test collector code.
- **`smithy-go` `transport/http/md5_checksum.go:13` (MD5):** its only caller, `AddContentChecksumMiddleware`, is never called in the sources I searched. This overrides the scanner's "unknown".
- **`google/uuid` `hash.go:50` (MD5) and `:58` (SHA-1):** the app only uses random UUIDs, not the name-based ones.
- **`x/net` `websocket/hybi.go:391` (SHA-1) and `xsrftoken/xsrf.go:47` (HMAC-SHA1):** `x/net` is pulled in only through glamour, and I found nothing that calls these.
- **`protobuf` `internal/cmd/generate-corpus/main.go` lines 117, 125, 133 (SHA-1):** a standalone generator program.

I found no Ed25519, X25519, ECDH or DSA uses in the dependencies.

```json
{"claims": [
{"component":"github.com/aws/aws-sdk-go-v2/credentials","file":"ssocreds/sso_cached_token.go","lines":[32,32],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/credentials","file":"logincreds/dpop.go","lines":[65,65],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/credentials","file":"logincreds/dpop.go","lines":[83,83],"algorithm":"ECDSA","what":"key","verdict":"reachable"},
{"component":"github.com/pkoukk/tiktoken-go","file":"load.go","lines":[53,53],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"golang.org/x/oauth2","file":"jws/jws.go","lines":[160,160],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/oauth2","file":"jws/jws.go","lines":[179,179],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/oauth2","file":"internal/oauth2.go","lines":[27,27],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2/internal/v4a","file":"internal/crypto/ecc.go","lines":[70,70],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2","file":"internal/awstesting/certificate_utils.go","lines":[82,82],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2","file":"internal/awstesting/certificate_utils.go","lines":[103,103],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2","file":"internal/awstesting/certificate_utils.go","lines":[133,133],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2","file":"internal/awstesting/certificate_utils.go","lines":[154,154],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetricgrpc","file":"internal/otest/collector.go","lines":[421,421],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp","file":"internal/otest/collector.go","lines":[421,421],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/aws/smithy-go","file":"transport/http/md5_checksum.go","lines":[13,13],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/uuid","file":"hash.go","lines":[50,50],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/uuid","file":"hash.go","lines":[58,58],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/net","file":"websocket/hybi.go","lines":[391,391],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/net","file":"xsrftoken/xsrf.go","lines":[47,47],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"google.golang.org/protobuf","file":"internal/cmd/generate-corpus/main.go","lines":[117,117],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"google.golang.org/protobuf","file":"internal/cmd/generate-corpus/main.go","lines":[125,125],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"google.golang.org/protobuf","file":"internal/cmd/generate-corpus/main.go","lines":[133,133],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"}
]}
```