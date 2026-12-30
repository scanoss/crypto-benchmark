These verdicts come from reading the source and tracing calls by hand, because there is no Go toolchain here to build a call graph. I did not check every dependency's cryptographic calls, so the list is partial. I left out generic `x509.Parse*` calls and TLS sessions whose key type isn't fixed. I also left out the `golang.org/x/crypto` ssh, acme, ocsp and pkcs12 packages, which the application never imports.

**Reachable**
- **`go-sql-driver/mysql` `auth.go`:** the application's MySQL store pulls in the driver, and its authentication paths are reachable.
  - Lines 169–183: `scramblePassword` uses SHA-1 for native password authentication.
  - Lines 227–228: `encryptPassword` does RSA-OAEP with SHA-1.
  - Lines 434 and 466: the driver parses the server's RSA public key.
  - Lines 232–265: `authEd25519` does Ed25519 authentication (MariaDB), via `filippo.io/edwards25519`.
- **`lib/pq` `conn.go`:** lines 1308 and 1482 compute MD5 for PostgreSQL password authentication.
- **`lithammer/shortuuid` `shortuuid.go`:** line 72 hashes with SHA-1. `NewWithNamespace`, which calls it, is called from `user_service_memo_import.go`.

**Unreachable**
- **`golang-jwt/jwt/v5`:** the application signs and verifies only HS256. Its key function rejects any other algorithm before verification, so the RSA, RSA-PSS, ECDSA and Ed25519 code never runs.
  - `rsa.go` lines 65 and 88; `rsa_pss.go` lines 103 and 127.
  - `ecdsa.go` lines 83 and 111; `ed25519.go` lines 49 and 73.
  - Key parsing in `rsa_utils.go` (lines 27, 63, 90, 94), `ecdsa_utils.go` (27, 54) and `ed25519_utils.go` (28, 53).
- **`aws-sdk-go-v2` credentials and signing:**
  - `internal/v4a` signs with ECDSA at line 480 of `v4a.go` and verifies in `internal/crypto/ecc.go` line 70. The application uses a plain S3 bucket with static credentials, so it never takes the multi-region signing path.
  - `credentials/logincreds/dpop.go` signs with ECDSA at line 65 and parses an EC key at line 83. It is only used for login-session profiles, which static credentials bypass.
  - `credentials/ssocreds/sso_cached_token.go` line 32 uses SHA-1. It is only used for SSO profiles.
  - `service/internal/checksum/algorithms.go` line 98 uses SHA-1, but only if SHA-1 is chosen as the checksum algorithm. Line 165 (MD5) is defined but never called.
- **`aws/smithy-go` `transport/http/md5_checksum.go` line 13:** it is called only by `AddContentChecksumMiddleware`, which nothing calls.
- **`cloud.google.com/go/auth`:** the application builds its Gemini client with an API key (`BackendGeminiAPI`), so the Google credential-detection path is not used.
  - `internal/jwt/jwt.go` line 131 signs, and lines 194–202 verify with RSA and ECDSA.
  - `internal/internal.go` lines 90–92 parse private keys.
  - `credentials/idtoken/validate.go` line 242 verifies ECDSA, and no package imports it.
- **`gorilla/websocket` `util.go` line 20:** SHA-1 for the WebSocket accept key. Only the unused `genai` Live API imports it.
- **Never imported:**
  - `coder/websocket` `accept.go` line 373 (SHA-1).
  - `golang.org/x/net/websocket` `hybi.go` line 391 (SHA-1).
  - `golang.org/x/net/xsrftoken` `xsrf.go` line 47 (HMAC-SHA-1).
- **`google/uuid` `hash.go`:** lines 50 (MD5) and 58 (SHA-1). `shortuuid` has its own SHA-1 hashing and does not call these.

```json
{"claims": [
{"component": "github.com/go-sql-driver/mysql", "file": "auth.go", "lines": [169, 183], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "github.com/go-sql-driver/mysql", "file": "auth.go", "lines": [227, 228], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "reachable"},
{"component": "github.com/go-sql-driver/mysql", "file": "auth.go", "lines": [434, 434], "algorithm": "RSA", "what": "key", "verdict": "reachable"},
{"component": "github.com/go-sql-driver/mysql", "file": "auth.go", "lines": [466, 466], "algorithm": "RSA", "what": "key", "verdict": "reachable"},
{"component": "github.com/go-sql-driver/mysql", "file": "auth.go", "lines": [232, 265], "algorithm": "Ed25519", "what": "signature", "verdict": "reachable"},
{"component": "github.com/lib/pq", "file": "conn.go", "lines": [1482, 1482], "algorithm": "MD5", "what": "hash", "verdict": "reachable"},
{"component": "github.com/lithammer/shortuuid/v4", "file": "shortuuid.go", "lines": [72, 72], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "github.com/golang-jwt/jwt/v5", "file": "rsa.go", "lines": [65, 65], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "github.com/golang-jwt/jwt/v5", "file": "rsa.go", "lines": [88, 88], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "github.com/golang-jwt/jwt/v5", "file": "rsa_pss.go", "lines": [103, 103], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "github.com/golang-jwt/jwt/v5", "file": "rsa_pss.go", "lines": [127, 127], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "github.com/golang-jwt/jwt/v5", "file": "ecdsa.go", "lines": [83, 83], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "github.com/golang-jwt/jwt/v5", "file": "ecdsa.go", "lines": [111, 111], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "github.com/golang-jwt/jwt/v5", "file": "ed25519.go", "lines": [49, 49], "algorithm": "Ed25519", "what": "signature", "verdict": "unreachable"},
{"component": "github.com/golang-jwt/jwt/v5", "file": "ed25519.go", "lines": [73, 73], "algorithm": "Ed25519", "what": "signature", "verdict": "unreachable"},
{"component": "github.com/golang-jwt/jwt/v5", "file": "rsa_utils.go", "lines": [27, 28], "algorithm": "RSA", "what": "key", "verdict": "unreachable"},
{"component": "github.com/golang-jwt/jwt/v5", "file": "rsa_utils.go", "lines": [63, 64], "algorithm": "RSA", "what": "key", "verdict": "unreachable"},
{"component": "github.com/golang-jwt/jwt/v5", "file": "rsa_utils.go", "lines": [90, 94], "algorithm": "RSA", "what": "key", "verdict": "unreachable"},
{"component": "github.com/golang-jwt/jwt/v5", "file": "ecdsa_utils.go", "lines": [27, 28], "algorithm": "ECDSA", "what": "key", "verdict": "unreachable"},
{"component": "github.com/golang-jwt/jwt/v5", "file": "ecdsa_utils.go", "lines": [54, 55], "algorithm": "ECDSA", "what": "key", "verdict": "unreachable"},
{"component": "github.com/golang-jwt/jwt/v5", "file": "ed25519_utils.go", "lines": [28, 28], "algorithm": "Ed25519", "what": "key", "verdict": "unreachable"},
{"component": "github.com/golang-jwt/jwt/v5", "file": "ed25519_utils.go", "lines": [53, 53], "algorithm": "Ed25519", "what": "key", "verdict": "unreachable"},
{"component": "github.com/aws/aws-sdk-go-v2/internal/v4a", "file": "v4a.go", "lines": [480, 480], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "github.com/aws/aws-sdk-go-v2/internal/v4a", "file": "internal/crypto/ecc.go", "lines": [70, 70], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "github.com/aws/aws-sdk-go-v2/credentials", "file": "logincreds/dpop.go", "lines": [65, 65], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "github.com/aws/aws-sdk-go-v2/credentials", "file": "logincreds/dpop.go", "lines": [83, 83], "algorithm": "ECDSA", "what": "key", "verdict": "unreachable"},
{"component": "github.com/aws/aws-sdk-go-v2/credentials", "file": "ssocreds/sso_cached_token.go", "lines": [32, 32], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "github.com/aws/aws-sdk-go-v2/service/internal/checksum", "file": "algorithms.go", "lines": [98, 98], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "github.com/aws/aws-sdk-go-v2/service/internal/checksum", "file": "algorithms.go", "lines": [165, 165], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "github.com/aws/smithy-go", "file": "transport/http/md5_checksum.go", "lines": [13, 13], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "cloud.google.com/go/auth", "file": "internal/jwt/jwt.go", "lines": [131, 131], "algorithm": "unknown", "what": "signature", "verdict": "unreachable"},
{"component": "cloud.google.com/go/auth", "file": "internal/jwt/jwt.go", "lines": [195, 195], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "cloud.google.com/go/auth", "file": "internal/jwt/jwt.go", "lines": [202, 202], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "cloud.google.com/go/auth", "file": "credentials/idtoken/validate.go", "lines": [242, 242], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "github.com/gorilla/websocket", "file": "util.go", "lines": [20, 20], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "github.com/coder/websocket", "file": "accept.go", "lines": [373, 373], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "golang.org/x/net", "file": "websocket/hybi.go", "lines": [391, 391], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "golang.org/x/net", "file": "xsrftoken/xsrf.go", "lines": [47, 47], "algorithm": "SHA-1", "what": "mac", "verdict": "unreachable"},
{"component": "github.com/google/uuid", "file": "hash.go", "lines": [50, 50], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "github.com/google/uuid", "file": "hash.go", "lines": [58, 58], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```