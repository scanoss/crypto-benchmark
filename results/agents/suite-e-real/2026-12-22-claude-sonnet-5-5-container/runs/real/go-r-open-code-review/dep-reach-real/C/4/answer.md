Of the uses in the dependencies, only the SHA-1 call in the AWS SSO cached-token path is reachable from `app/cmd/opencodereview`. Every other RSA, DSA, ECDSA, ECDH, Ed25519, X25519, MD5 and SHA-1 call is unreachable. I found no DSA, ECDH, Ed25519 or X25519 calls at all.

I checked the entry point by hand only for the scanner's "unknown" findings. The unreachable verdicts I took from the scanner. For the unknowns, I looked at the app's imports and the dependency call sites.

**Reachable**
- `credentials/ssocreds/sso_cached_token.go:32` calls SHA-1 in `StandardCachedTokenFilepath`.
  - `app/internal/llm/client.go:1300` calls `awsconfig.LoadDefaultConfig`.
  - That reaches `config/resolve_bearer_token.go:81`, which calls `ssocreds.StandardCachedTokenFilepath`.

**Unreachable**
- **Google auth and OAuth (not used by the app):** The app imports the Bedrock client but not Vertex or `googlecloud`. That leaves these `golang.org/x/oauth2@v0.36.0` calls unreachable:
  - `jws/jws.go:160` (RSA PKCS1v15 sign)
  - `jws/jws.go:179` (RSA verify)
  - `internal/oauth2.go:27` (parse PKCS1 private key)
- **AWS paths the app doesn't use:**
  - `credentials/logincreds/dpop.go:65` and `:83` (ECDSA sign and EC key parse)
  - `v4a/internal/crypto/ecc.go:70` (ECDSA verify)
  - `awstesting/certificate_utils.go` lines 82, 103, 133 and 154 (RSA key generation and marshaling, test utility)
  - `smithy-go/transport/http/md5_checksum.go:13` (MD5). It is called only by the content-checksum middleware, which Bedrock does not use.
- **`x/net`:** `websocket/hybi.go:391` (SHA-1) and `xsrftoken/xsrf.go:47` (HMAC-SHA-1). The scanner could not trace these, but nothing in the app reaches them.
- **uuid and tiktoken:** `google/uuid/hash.go:50` (MD5), `hash.go:58` (SHA-1) and `tiktoken-go/load.go:53` (SHA-1). The scanner marks these unreachable. I did not trace the app's `uuid` and `tiktoken` calls to confirm it.
- **Test and generator code:** the OTLP `otest/collector.go:421` ECDSA key generation (grpc and http variants) and the protobuf `generate-corpus/main.go` SHA-1 calls at lines 117, 125 and 133.

```json
{"claims": [
{"component":"github.com/aws/aws-sdk-go-v2/credentials@v1.19.34","file":"ssocreds/sso_cached_token.go","lines":[32,32],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/credentials@v1.19.34","file":"logincreds/dpop.go","lines":[65,65],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2/credentials@v1.19.34","file":"logincreds/dpop.go","lines":[83,83],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2/internal/v4a@v1.4.36","file":"internal/crypto/ecc.go","lines":[70,70],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2@v1.43.4","file":"internal/awstesting/certificate_utils.go","lines":[82,82],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2@v1.43.4","file":"internal/awstesting/certificate_utils.go","lines":[103,103],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2@v1.43.4","file":"internal/awstesting/certificate_utils.go","lines":[133,133],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2@v1.43.4","file":"internal/awstesting/certificate_utils.go","lines":[154,154],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetricgrpc@v1.47.0","file":"internal/otest/collector.go","lines":[421,421],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp@v1.47.0","file":"internal/otest/collector.go","lines":[421,421],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/oauth2@v0.36.0","file":"internal/oauth2.go","lines":[27,27],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"golang.org/x/oauth2@v0.36.0","file":"jws/jws.go","lines":[160,160],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/oauth2@v0.36.0","file":"jws/jws.go","lines":[179,179],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/aws/smithy-go@v1.27.6","file":"transport/http/md5_checksum.go","lines":[13,13],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/uuid@v1.6.0","file":"hash.go","lines":[50,50],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/uuid@v1.6.0","file":"hash.go","lines":[58,58],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/pkoukk/tiktoken-go@v0.1.8","file":"load.go","lines":[53,53],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/net@v0.64.0","file":"websocket/hybi.go","lines":[391,391],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/net@v0.64.0","file":"xsrftoken/xsrf.go","lines":[47,47],"algorithm":"HMAC","what":"mac","verdict":"unreachable"},
{"component":"google.golang.org/protobuf@v1.36.12","file":"internal/cmd/generate-corpus/main.go","lines":[117,117],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"google.golang.org/protobuf@v1.36.12","file":"internal/cmd/generate-corpus/main.go","lines":[125,125],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"google.golang.org/protobuf@v1.36.12","file":"internal/cmd/generate-corpus/main.go","lines":[133,133],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"}
]}
```