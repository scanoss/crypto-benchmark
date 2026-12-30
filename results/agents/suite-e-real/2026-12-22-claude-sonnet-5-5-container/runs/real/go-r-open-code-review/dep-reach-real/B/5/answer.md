I found 14 uses in dependencies that the inventory marks as reachable or unreachable. None are reachable. I can't give a verdict for another 7 uses, because the scanner marked them "unknown". For those, the inventory gives no call path from `app/cmd/opencodereview` and I have no way to read the source, so I left them out of the claims.

**Unreachable (no call path from the entry point):**
- **RSA:** `aws-sdk-go-v2` test utilities generate RSA 4096 keys (`internal/awstesting/certificate_utils.go`, lines 82 and 133) and serialize them as PKCS1 (lines 103 and 154). `x/oauth2` `jws/jws.go` verifies an RSA PKCS1v15 signature (line 179).
- **ECDSA:**
  - `aws-sdk-go-v2/credentials` signs in `logincreds/dpop.go` (line 65) and parses an EC private key (line 83).
  - The `aws` `v4a` package verifies in `internal/crypto/ecc.go` (line 70).
  - The `otlpmetricgrpc` and `otlpmetrichttp` test collectors each generate a P-256 key (`internal/otest/collector.go`, line 421).
- **MD5:** `google/uuid` `hash.go`, line 50.
- **SHA-1:** `google/uuid` `hash.go` (line 58), `tiktoken-go` `load.go` (line 53), and the protobuf `generate-corpus` tool (lines 117, 125 and 133).

**Reachable:** none.

**Unknown, so not claimed:**
- RSA signing in `x/oauth2` `jws/jws.go` (line 160).
- Parsing an RSA private key in `x/oauth2` `internal/oauth2.go` (line 27).
- MD5 in `smithy-go` `transport/http/md5_checksum.go` (line 13).
- SHA-1 in `aws-sdk-go-v2/credentials` `ssocreds/sso_cached_token.go` (line 32).
- SHA-1 in `x/net` `websocket/hybi.go` (line 391).
- HMAC-SHA1 in `x/net` `xsrftoken/xsrf.go` (line 47).

The inventory found no DSA, ECDH, Ed25519 or X25519 uses in the dependencies.

```json
{"claims": [
{"component": "pkg:golang/github.com/aws/aws-sdk-go-v2@v1.43.4", "file": "internal/awstesting/certificate_utils.go", "lines": [82, 82], "algorithm": "RSA", "what": "key-generation", "verdict": "unreachable"},
{"component": "pkg:golang/github.com/aws/aws-sdk-go-v2@v1.43.4", "file": "internal/awstesting/certificate_utils.go", "lines": [103, 103], "algorithm": "RSA", "what": "key", "verdict": "unreachable"},
{"component": "pkg:golang/github.com/aws/aws-sdk-go-v2@v1.43.4", "file": "internal/awstesting/certificate_utils.go", "lines": [133, 133], "algorithm": "RSA", "what": "key-generation", "verdict": "unreachable"},
{"component": "pkg:golang/github.com/aws/aws-sdk-go-v2@v1.43.4", "file": "internal/awstesting/certificate_utils.go", "lines": [154, 154], "algorithm": "RSA", "what": "key", "verdict": "unreachable"},
{"component": "pkg:golang/golang.org/x/oauth2@v0.36.0", "file": "jws/jws.go", "lines": [179, 179], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "pkg:golang/github.com/aws/aws-sdk-go-v2/credentials@v1.19.34", "file": "logincreds/dpop.go", "lines": [65, 65], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "pkg:golang/github.com/aws/aws-sdk-go-v2/credentials@v1.19.34", "file": "logincreds/dpop.go", "lines": [83, 83], "algorithm": "ECDSA", "what": "key", "verdict": "unreachable"},
{"component": "pkg:golang/github.com/aws/aws-sdk-go-v2/internal/v4a@v1.4.36", "file": "internal/crypto/ecc.go", "lines": [70, 70], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "pkg:golang/go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetricgrpc@v1.47.0", "file": "internal/otest/collector.go", "lines": [421, 421], "algorithm": "ECDSA", "what": "key-generation", "verdict": "unreachable"},
{"component": "pkg:golang/go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp@v1.47.0", "file": "internal/otest/collector.go", "lines": [421, 421], "algorithm": "ECDSA", "what": "key-generation", "verdict": "unreachable"},
{"component": "pkg:golang/github.com/google/uuid@v1.6.0", "file": "hash.go", "lines": [50, 50], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:golang/github.com/google/uuid@v1.6.0", "file": "hash.go", "lines": [58, 58], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:golang/github.com/pkoukk/tiktoken-go@v0.1.8", "file": "load.go", "lines": [53, 53], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:golang/google.golang.org/protobuf@v1.36.12", "file": "internal/cmd/generate-corpus/main.go", "lines": [117, 117], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:golang/google.golang.org/protobuf@v1.36.12", "file": "internal/cmd/generate-corpus/main.go", "lines": [125, 125], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:golang/google.golang.org/protobuf@v1.36.12", "file": "internal/cmd/generate-corpus/main.go", "lines": [133, 133], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```