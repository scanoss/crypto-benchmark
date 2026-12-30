Across the dependencies, the inventory shows none of these uses reachable from `app/cmd/opencodereview`. It lists no X25519, Ed25519, ECDH or DSA in any dependency. The one reachable RSA use, `rsa.VerifyPKCS1v15` in `internal/chatgptauth/jwt.go`, is the application's own code. That puts it out of scope, so I left it out.

For 8 of the findings, the scanner's reachability is "unknown". Its call chain for each stops at the standard-library function, with no path back to the entry point. I have not confirmed these by reading the source. Since no call path from the entry point is shown, I marked them "unreachable", but treat those 8 as less certain.

**Unreachable**
- **RSA:** `aws-sdk-go-v2` test certificate helpers (`certificate_utils.go`, lines 82 and 133) and `x/oauth2` `jws.Verify` (line 179).
- **ECDSA:**
  - the AWS DPoP signing in `credentials`
  - the AWS v4a verify
  - the otel collector test key generation (grpc and http exporters)
- **MD5 and SHA-1:**
  - `google/uuid` (`hash.go`, lines 50 and 58)
  - `tiktoken-go` `load.go` (line 53)
  - the protobuf `generate-corpus` tool (lines 117, 125 and 133)

**Unreachable, scanner status "unknown"**
- `x/oauth2` `jws.Sign` (RSA PKCS1v15, line 160). The scanner reports this as two findings, which I list as one claim.
- `smithy-go` MD5 checksum (`md5_checksum.go`, line 13).
- AWS `ssocreds` SHA-1 (`sso_cached_token.go`, line 32).
- `x/net` websocket SHA-1 (`hybi.go`, line 391).
- `x/net` `xsrftoken` HMAC-SHA1 (`xsrf.go`, line 47). The scanner reports this as two findings (HMAC and SHA-1), which I list as one claim.

```json
{"claims": [
{"component":"pkg:golang/github.com/aws/aws-sdk-go-v2@v1.43.4","file":"internal/awstesting/certificate_utils.go","lines":[82,82],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:golang/github.com/aws/aws-sdk-go-v2@v1.43.4","file":"internal/awstesting/certificate_utils.go","lines":[133,133],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/oauth2@v0.36.0","file":"jws/jws.go","lines":[160,160],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/oauth2@v0.36.0","file":"jws/jws.go","lines":[179,179],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:golang/github.com/aws/aws-sdk-go-v2/credentials@v1.19.34","file":"logincreds/dpop.go","lines":[65,65],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:golang/github.com/aws/aws-sdk-go-v2/internal/v4a@v1.4.36","file":"internal/crypto/ecc.go","lines":[70,70],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:golang/go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetricgrpc@v1.47.0","file":"internal/otest/collector.go","lines":[421,421],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:golang/go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp@v1.47.0","file":"internal/otest/collector.go","lines":[421,421],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:golang/github.com/aws/smithy-go@v1.27.6","file":"transport/http/md5_checksum.go","lines":[13,13],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:golang/github.com/google/uuid@v1.6.0","file":"hash.go","lines":[50,50],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:golang/github.com/google/uuid@v1.6.0","file":"hash.go","lines":[58,58],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:golang/github.com/aws/aws-sdk-go-v2/credentials@v1.19.34","file":"ssocreds/sso_cached_token.go","lines":[32,32],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:golang/github.com/pkoukk/tiktoken-go@v0.1.8","file":"load.go","lines":[53,53],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/net@v0.64.0","file":"websocket/hybi.go","lines":[391,391],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/net@v0.64.0","file":"xsrftoken/xsrf.go","lines":[47,47],"algorithm":"SHA-1","what":"mac","verdict":"unreachable"},
{"component":"pkg:golang/google.golang.org/protobuf@v1.36.12","file":"internal/cmd/generate-corpus/main.go","lines":[117,117],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:golang/google.golang.org/protobuf@v1.36.12","file":"internal/cmd/generate-corpus/main.go","lines":[125,125],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:golang/google.golang.org/protobuf@v1.36.12","file":"internal/cmd/generate-corpus/main.go","lines":[133,133],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"}
]}
```