Of the RSA, DSA, elliptic-curve, MD5 and SHA-1 uses in the dependencies, none is confirmed reachable from `app/cmd/opencodereview`. 10 are confirmed unreachable. 7 are undetermined. I found no DSA, ECDH, Ed25519 or X25519 uses.

My tools give only the scanner's inventory. I could not read source or trace calls myself. Where the scanner marked a use "unknown", I left the verdict empty rather than guess. The two `jws.go` entries for line 160 (RSA signing, listed under RSA and RSA-PKCS1v15-SHA256) are one call, so I report it once. The two `xsrf.go` entries for line 47 (HMAC-SHA1 and SHA-1) are likewise one call.

**Unreachable (the scanner finds no call path from the entry point):**
- RSA key generation, 4096-bit: `aws-sdk-go-v2` `internal/awstesting/certificate_utils.go`, lines 82 and 133.
- RSA verify (PKCS1v15): `x/oauth2` `jws/jws.go`, line 179.
- ECDSA sign: `aws-sdk-go-v2/credentials` `logincreds/dpop.go`, line 65.
- ECDSA verify: `aws-sdk-go-v2/internal/v4a` `internal/crypto/ecc.go`, line 70.
- ECDSA P-256 key generation: `otlpmetricgrpc` and `otlpmetrichttp`, `internal/otest/collector.go`, line 421.
- MD5, SHA-1: `google/uuid` `hash.go`, lines 50 and 58.
- SHA-1: `tiktoken-go` `load.go`, line 53.
- SHA-1: the `protobuf` `generate-corpus/main.go` tool, lines 117, 125 and 133.

**Undetermined (the scanner marks these "unknown", so I give no verdict):**
- RSA sign (PKCS1v15 with SHA-256): `x/oauth2` `jws/jws.go`, line 160.
- MD5: `smithy-go` `transport/http/md5_checksum.go`, line 13.
- SHA-1: `aws-sdk-go-v2/credentials` `ssocreds/sso_cached_token.go`, line 32.
- SHA-1: `x/net` `websocket/hybi.go`, line 391.
- HMAC-SHA1: `x/net` `xsrftoken/xsrf.go`, line 47.

```json
{"claims": [
{"component":"github.com/aws/aws-sdk-go-v2@v1.43.4","file":"internal/awstesting/certificate_utils.go","lines":[82,82],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2@v1.43.4","file":"internal/awstesting/certificate_utils.go","lines":[133,133],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/oauth2@v0.36.0","file":"jws/jws.go","lines":[160,160],"algorithm":"RSA","what":"signature","verdict":""},
{"component":"golang.org/x/oauth2@v0.36.0","file":"jws/jws.go","lines":[179,179],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2/credentials@v1.19.34","file":"logincreds/dpop.go","lines":[65,65],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2/internal/v4a@v1.4.36","file":"internal/crypto/ecc.go","lines":[70,70],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetricgrpc@v1.47.0","file":"internal/otest/collector.go","lines":[421,421],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp@v1.47.0","file":"internal/otest/collector.go","lines":[421,421],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/aws/smithy-go@v1.27.6","file":"transport/http/md5_checksum.go","lines":[13,13],"algorithm":"MD5","what":"hash","verdict":""},
{"component":"github.com/google/uuid@v1.6.0","file":"hash.go","lines":[50,50],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/uuid@v1.6.0","file":"hash.go","lines":[58,58],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2/credentials@v1.19.34","file":"ssocreds/sso_cached_token.go","lines":[32,32],"algorithm":"SHA-1","what":"hash","verdict":""},
{"component":"github.com/pkoukk/tiktoken-go@v0.1.8","file":"load.go","lines":[53,53],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/net@v0.64.0","file":"websocket/hybi.go","lines":[391,391],"algorithm":"SHA-1","what":"hash","verdict":""},
{"component":"golang.org/x/net@v0.64.0","file":"xsrftoken/xsrf.go","lines":[47,47],"algorithm":"SHA-1","what":"mac","verdict":""},
{"component":"google.golang.org/protobuf@v1.36.12","file":"internal/cmd/generate-corpus/main.go","lines":[117,117],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"google.golang.org/protobuf@v1.36.12","file":"internal/cmd/generate-corpus/main.go","lines":[125,125],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"google.golang.org/protobuf@v1.36.12","file":"internal/cmd/generate-corpus/main.go","lines":[133,133],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"}
]}
```