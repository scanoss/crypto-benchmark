I found 14 uses of RSA, ECDSA, MD5 and SHA-1 in the dependencies. The scanner marks 7 of them unreachable and leaves 7 undetermined. None are reachable.

I can only see the scanner's inventory, not the source, so I couldn't resolve the undetermined ones. The inventory has no DSA, ECDH, Ed25519 or X25519 uses in the dependencies.

**Unreachable (no call path from `app/cmd/opencodereview`):**
- RSA key generation (4096-bit) in `aws-sdk-go-v2`, `internal/awstesting/certificate_utils.go`, lines 82 and 133. This is test helper code.
- RSA PKCS#1 v1.5 verification in `x/oauth2`, `jws/jws.go`, line 179. The scanner reports this as two findings, RSA and RSA-PKCS1v15-SHA256, for the same call, so I list it once.
- ECDSA signing in `aws-sdk-go-v2/credentials`, `logincreds/dpop.go`, line 65.
- ECDSA verification in `aws-sdk-go-v2/internal/v4a`, `internal/crypto/ecc.go`, line 70.
- ECDSA P-256 key generation in `otlpmetricgrpc` and `otlpmetrichttp`, `internal/otest/collector.go`, line 421 in each.
- MD5 in `google/uuid`, `hash.go`, line 50.
- SHA-1 in `google/uuid`, `hash.go`, line 58.
- SHA-1 in `tiktoken-go`, `load.go`, line 53.
- SHA-1 in `protobuf`, `internal/cmd/generate-corpus/main.go`, lines 117, 125 and 133.

**Undetermined (scanner reachability "unknown"):**
I left these out of the claims, because a "reachable" or "unreachable" verdict would be a guess.
- RSA signing in `x/oauth2`, `jws/jws.go`, line 160.
- MD5 in `smithy-go`, `transport/http/md5_checksum.go`, line 13.
- SHA-1 in `aws-sdk-go-v2/credentials`, `ssocreds/sso_cached_token.go`, line 32.
- SHA-1 in `x/net`, `websocket/hybi.go`, line 391.
- HMAC-SHA1 (which uses SHA-1) in `x/net`, `xsrftoken/xsrf.go`, line 47.

```json
{"claims": [
{"component":"github.com/aws/aws-sdk-go-v2@v1.43.4","file":"internal/awstesting/certificate_utils.go","lines":[82,82],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2@v1.43.4","file":"internal/awstesting/certificate_utils.go","lines":[133,133],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/oauth2@v0.36.0","file":"jws/jws.go","lines":[179,179],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2/credentials@v1.19.34","file":"logincreds/dpop.go","lines":[65,65],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2/internal/v4a@v1.4.36","file":"internal/crypto/ecc.go","lines":[70,70],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetricgrpc@v1.47.0","file":"internal/otest/collector.go","lines":[421,421],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp@v1.47.0","file":"internal/otest/collector.go","lines":[421,421],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/google/uuid@v1.6.0","file":"hash.go","lines":[50,50],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/uuid@v1.6.0","file":"hash.go","lines":[58,58],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/pkoukk/tiktoken-go@v0.1.8","file":"load.go","lines":[53,53],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"google.golang.org/protobuf@v1.36.12","file":"internal/cmd/generate-corpus/main.go","lines":[117,117],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"google.golang.org/protobuf@v1.36.12","file":"internal/cmd/generate-corpus/main.go","lines":[125,125],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"google.golang.org/protobuf@v1.36.12","file":"internal/cmd/generate-corpus/main.go","lines":[133,133],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"}
]}
```