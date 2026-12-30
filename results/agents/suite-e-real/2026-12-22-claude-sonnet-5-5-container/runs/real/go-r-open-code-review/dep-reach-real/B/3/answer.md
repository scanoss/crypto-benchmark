No use of RSA, DSA, elliptic-curve cryptography, MD5 or SHA-1 in a dependency has a call path from `app/cmd/opencodereview` in the inventory. The inventory marks 11 of the 17 uses it reports as unreachable. It marks the other 6 "unknown", which I report as unreachable too; see below. I found no DSA, ECDH, Ed25519 or X25519 uses in the dependencies.

The only reachable RSA use is `internal/chatgptauth/jwt.go`, which is the application's own code and so out of scope here.

**Unreachable, as the scanner marks them:**
- RSA key generation in `aws-sdk-go-v2` `internal/awstesting/certificate_utils.go`, lines 82 and 133.
- RSA PKCS1v15 verify in `x/oauth2` `jws/jws.go`, line 179. The scanner reports it as both RSA and RSA-PKCS1v15-SHA256, but it is one call, so I list it once.
- ECDSA sign in `aws-sdk-go-v2/credentials` `logincreds/dpop.go`, line 65.
- ECDSA verify in `aws-sdk-go-v2/internal/v4a` `internal/crypto/ecc.go`, line 70.
- ECDSA P-256 key generation in the `otlpmetricgrpc` and `otlpmetrichttp` `internal/otest/collector.go` test helpers, line 421 in each.
- MD5 in `google/uuid` `hash.go`, line 50, and SHA-1 in the same file, line 58.
- SHA-1 in `tiktoken-go` `load.go`, line 53.
- SHA-1 in the `protobuf` corpus generator `internal/cmd/generate-corpus/main.go`, lines 117, 125 and 133.

**Reachability "unknown" in the inventory:** The scanner found no call path for these six uses, and I could not trace one either. I report them as unreachable, but that is weaker than the findings above.
- RSA sign in `x/oauth2` `jws/jws.go`, line 160. It is probably an entry point for service-account auth, so check it by hand.
- MD5 in `smithy-go` `transport/http/md5_checksum.go`, line 13.
- SHA-1 in `aws-sdk-go-v2/credentials` `ssocreds/sso_cached_token.go`, line 32.
- SHA-1 in `x/net` `websocket/hybi.go`, line 391.
- HMAC-SHA-1 in `x/net` `xsrftoken/xsrf.go`, line 47. The scanner reports this line as both a MAC and a SHA-1 hash; I list it once as a MAC.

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
{"component":"pkg:golang/golang.org/x/net@v0.64.0","file":"xsrftoken/xsrf.go","lines":[47,47],"algorithm":"HMAC","what":"mac","verdict":"unreachable"},
{"component":"pkg:golang/google.golang.org/protobuf@v1.36.12","file":"internal/cmd/generate-corpus/main.go","lines":[117,117],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:golang/google.golang.org/protobuf@v1.36.12","file":"internal/cmd/generate-corpus/main.go","lines":[125,125],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:golang/google.golang.org/protobuf@v1.36.12","file":"internal/cmd/generate-corpus/main.go","lines":[133,133],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"}
]}
```