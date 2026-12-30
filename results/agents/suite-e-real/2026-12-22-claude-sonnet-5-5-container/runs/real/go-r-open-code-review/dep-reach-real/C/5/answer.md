Only one of the weak-crypto uses in the dependencies is reachable from `app/cmd/opencodereview`: the SHA-1 hash in the AWS SSO cache path. I found no reachable use of RSA, DSA, ECDSA, ECDH, Ed25519, X25519 or MD5.

I did not build a call graph. I took the scanner's reachability labels where it gave one. For its "unknown" ones I checked the imports and call sites by hand. I did not trace every unreachable call by hand, including the AWS DPoP ECDSA signing. The scanner's "unreachable" label for it may be wrong. `config.LoadDefaultConfig` reaches `logincreds`, and the interface calls that follow could reach it.

**Reachable**
- **SHA-1 in `aws-sdk-go-v2/credentials` (`ssocreds/sso_cached_token.go`, line 32):** `app/internal/llm/client.go:1300` calls `awsconfig.LoadDefaultConfig`. That reaches `config/resolve_credentials.go:239` and `resolve_bearer_token.go:81`. Both call `ssocreds.StandardCachedTokenFilepath`, which hashes the SSO session name with `sha1.New()`.

**Unreachable**
- **ECDSA, AWS `credentials/logincreds/dpop.go`:** `ecdsa.Sign` at line 65 and `x509.ParseECPrivateKey` at line 83.
- **ECDSA, AWS `internal/v4a/internal/crypto/ecc.go`:** `ecdsa.Verify` at line 70.
- **RSA, `aws-sdk-go-v2/internal/awstesting/certificate_utils.go`:** two `rsa.GenerateKey` calls (lines 82 and 133). It also marshals the resulting keys with `x509.MarshalPKCS1PrivateKey` (lines 103 and 154). This is test-support code.
- **ECDSA, OpenTelemetry `otest/collector.go`:** `ecdsa.GenerateKey` at line 421 in both the metric gRPC and metric HTTP exporters. This is test-support code.
- **RSA, `x/oauth2`:** `jws.go` signs at line 160 and verifies at line 179. `internal/oauth2.go:27` parses an RSA key. The app only uses the Bedrock provider, not the Google or Vertex providers that call these.
- **MD5, `aws/smithy-go/transport/http/md5_checksum.go:13`:** the content-checksum middleware is never added.
- **MD5 and SHA-1, `google/uuid/hash.go` (lines 50 and 58):** the app does not call `NewMD5` or `NewSHA1`.
- **SHA-1, `tiktoken-go/load.go:53`:** the app installs its own embedded loader, so the default cache-key code is not used.
- **SHA-1, `x/net` `websocket/hybi.go:391`:** the app does not use `x/net/websocket`.
- **HMAC-SHA1, `x/net` `xsrftoken/xsrf.go:47`:** the app does not use `xsrftoken`.
- **SHA-1, `protobuf/internal/cmd/generate-corpus/main.go` (lines 117, 125 and 133):** this is a separate `main` package for fuzz-corpus generation.

The file paths below are relative to each dependency's root. I recorded the `x/net` HMAC-SHA1 call as the algorithm "HMAC", with "SHA-1" only for the other hash uses.

```json
{"claims": [
{"component":"github.com/aws/aws-sdk-go-v2/credentials","file":"ssocreds/sso_cached_token.go","lines":[32,32],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/credentials","file":"logincreds/dpop.go","lines":[65,65],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2/credentials","file":"logincreds/dpop.go","lines":[83,83],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2/internal/v4a","file":"internal/crypto/ecc.go","lines":[70,70],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2","file":"internal/awstesting/certificate_utils.go","lines":[82,82],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2","file":"internal/awstesting/certificate_utils.go","lines":[103,103],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2","file":"internal/awstesting/certificate_utils.go","lines":[133,133],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2","file":"internal/awstesting/certificate_utils.go","lines":[154,154],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetricgrpc","file":"internal/otest/collector.go","lines":[421,421],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp","file":"internal/otest/collector.go","lines":[421,421],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/oauth2","file":"internal/oauth2.go","lines":[27,27],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"golang.org/x/oauth2","file":"jws/jws.go","lines":[160,160],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/oauth2","file":"jws/jws.go","lines":[179,179],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/aws/smithy-go","file":"transport/http/md5_checksum.go","lines":[13,13],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/uuid","file":"hash.go","lines":[50,50],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/uuid","file":"hash.go","lines":[58,58],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/pkoukk/tiktoken-go","file":"load.go","lines":[53,53],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/net","file":"websocket/hybi.go","lines":[391,391],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/net","file":"xsrftoken/xsrf.go","lines":[47,47],"algorithm":"HMAC","what":"mac","verdict":"unreachable"},
{"component":"google.golang.org/protobuf","file":"internal/cmd/generate-corpus/main.go","lines":[117,117],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"google.golang.org/protobuf","file":"internal/cmd/generate-corpus/main.go","lines":[125,125],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"google.golang.org/protobuf","file":"internal/cmd/generate-corpus/main.go","lines":[133,133],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"}
]}
```