Two kinds of use are reachable from `app/cmd/memos`. One is the MySQL driver's password authentication. The other is the PostgreSQL MD5 login and the SHA-1 name hash in `shortuuid`. Everything else I found in the dependencies is never called. I traced reachability by reading source and imports. No call-graph tool was available, so the "unreachable" verdicts rest on import and call tracing.

**Reachable**
- **`shortuuid` v4.3.0:** `NewWithNamespace` calls `hashedUUID`, which uses SHA-1 (line 72). The app calls it at `server/api/user_service_memo_import.go:78`.
- **`go-sql-driver/mysql` v1.10.2:** the app selects this driver at runtime (`--driver mysql`). The driver's `auth.go` then runs:
  - SHA-1 password scrambling (`scramblePassword`, lines 169–171).
  - RSA-OAEP password encryption with a SHA-1 hash (lines 227–228).
  - Parsing the server's RSA public key (lines 434 and 466).
  - MariaDB Ed25519 authentication through `filippo.io/edwards25519` (lines 237–259).
- **`lib/pq` v1.12.3:** `md5s` is used for PostgreSQL MD5 authentication (`conn.go` lines 1308 and 1482).

**Unreachable**
- **`golang-jwt/jwt/v5`:** the app only signs and verifies HS256, and its key function rejects any other algorithm. The ECDSA, Ed25519, RSA and RSA-PSS code is never called.
- **`google/uuid`:** the app only uses the random version, so `NewMD5` and `NewSHA1` are never called.
- **AWS SDK and `smithy-go`:**
  - The S3 client uses static credentials and only PutObject, GetObject, HeadObject and DeleteObject, and checksums are "when required" only.
  - So the SSO SHA-1 cache name, the DPoP ECDSA signing, the checksum SHA-1 and MD5, the Content-MD5 middleware and the SigV4a ECDSA code are never called.
- **`cloud.google.com/go/auth` and `oauth2/jws`:** the Gemini client uses an API key, so ID-token validation and JWT signing are never called.
- **WebSocket and XSRF code:** `gorilla/websocket`, `coder/websocket`, `x/net/websocket` and `xsrftoken` use SHA-1, but nothing the app calls reaches them.
- **`enterprise-certificate-proxy`:** the RSA-OAEP use in `pkcs11.go` is never called.
- **`x/crypto`:** nothing reachable imports the `ssh`, `acme`, `otr`, `nacl` or `ed25519` packages.

I did not list every unreachable use. I left out the test code, the sample or tool programs (such as `cshared` and `acmeprobe`), the generated Google API clients and the remaining internals of unreachable packages. The `x/crypto` entries below are only a sample.

```json
{"claims": [
{"component": "github.com/lithammer/shortuuid/v4", "file": "shortuuid.go", "lines": [72, 72], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "github.com/go-sql-driver/mysql", "file": "auth.go", "lines": [169, 171], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "github.com/go-sql-driver/mysql", "file": "auth.go", "lines": [227, 228], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "reachable"},
{"component": "github.com/go-sql-driver/mysql", "file": "auth.go", "lines": [227, 227], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "github.com/go-sql-driver/mysql", "file": "auth.go", "lines": [434, 434], "algorithm": "RSA", "what": "key", "verdict": "reachable"},
{"component": "github.com/go-sql-driver/mysql", "file": "auth.go", "lines": [466, 466], "algorithm": "RSA", "what": "key", "verdict": "reachable"},
{"component": "github.com/go-sql-driver/mysql", "file": "auth.go", "lines": [237, 242], "algorithm": "Ed25519", "what": "signature", "verdict": "reachable"},
{"component": "github.com/go-sql-driver/mysql", "file": "auth.go", "lines": [247, 252], "algorithm": "Ed25519", "what": "signature", "verdict": "reachable"},
{"component": "github.com/go-sql-driver/mysql", "file": "auth.go", "lines": [259, 264], "algorithm": "Ed25519", "what": "signature", "verdict": "reachable"},
{"component": "github.com/lib/pq", "file": "conn.go", "lines": [1482, 1482], "algorithm": "MD5", "what": "hash", "verdict": "reachable"},
{"component": "github.com/golang-jwt/jwt/v5", "file": "ecdsa.go", "lines": [83, 83], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "github.com/golang-jwt/jwt/v5", "file": "ecdsa.go", "lines": [111, 111], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "github.com/golang-jwt/jwt/v5", "file": "ed25519.go", "lines": [49, 49], "algorithm": "Ed25519", "what": "signature", "verdict": "unreachable"},
{"component": "github.com/golang-jwt/jwt/v5", "file": "rsa.go", "lines": [65, 65], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "github.com/golang-jwt/jwt/v5", "file": "rsa.go", "lines": [88, 88], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "github.com/golang-jwt/jwt/v5", "file": "rsa_pss.go", "lines": [103, 103], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "github.com/golang-jwt/jwt/v5", "file": "rsa_pss.go", "lines": [127, 127], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "github.com/golang-jwt/jwt/v5", "file": "ecdsa_utils.go", "lines": [27, 27], "algorithm": "ECDSA", "what": "key", "verdict": "unreachable"},
{"component": "github.com/golang-jwt/jwt/v5", "file": "rsa_utils.go", "lines": [90, 90], "algorithm": "RSA", "what": "key", "verdict": "unreachable"},
{"component": "github.com/google/uuid", "file": "hash.go", "lines": [50, 50], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "github.com/google/uuid", "file": "hash.go", "lines": [58, 58], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "github.com/aws/aws-sdk-go-v2/credentials", "file": "ssocreds/sso_cached_token.go", "lines": [32, 32], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "github.com/aws/aws-sdk-go-v2/credentials", "file": "logincreds/dpop.go", "lines": [65, 65], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "github.com/aws/aws-sdk-go-v2/credentials", "file": "logincreds/dpop.go", "lines": [83, 83], "algorithm": "ECDSA", "what": "key", "verdict": "unreachable"},
{"component": "github.com/aws/aws-sdk-go-v2/service/internal/checksum", "file": "algorithms.go", "lines": [98, 98], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "github.com/aws/aws-sdk-go-v2/service/internal/checksum", "file": "algorithms.go", "lines": [165, 165], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "github.com/aws/aws-sdk-go-v2/internal/v4a", "file": "internal/crypto/ecc.go", "lines": [70, 70], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "github.com/aws/aws-sdk-go-v2/internal/v4a", "file": "v4a.go", "lines": [480, 480], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "github.com/aws/smithy-go", "file": "transport/http/md5_checksum.go", "lines": [13, 13], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "github.com/coder/websocket", "file": "accept.go", "lines": [373, 373], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "github.com/gorilla/websocket", "file": "util.go", "lines": [20, 20], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "golang.org/x/net", "file": "websocket/hybi.go", "lines": [391, 391], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "golang.org/x/net", "file": "xsrftoken/xsrf.go", "lines": [47, 47], "algorithm": "SHA-1", "what": "mac", "verdict": "unreachable"},
{"component": "cloud.google.com/go/auth", "file": "credentials/idtoken/validate.go", "lines": [242, 242], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "cloud.google.com/go/auth", "file": "credentials/idtoken/validate.go", "lines": [207, 207], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "cloud.google.com/go/auth", "file": "internal/jwt/jwt.go", "lines": [195, 195], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "cloud.google.com/go/auth", "file": "internal/jwt/jwt.go", "lines": [202, 202], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "golang.org/x/oauth2", "file": "jws/jws.go", "lines": [160, 160], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "golang.org/x/oauth2", "file": "jws/jws.go", "lines": [179, 179], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "github.com/googleapis/enterprise-certificate-proxy", "file": "internal/signer/linux/pkcs11/pkcs11.go", "lines": [241, 241], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "unreachable"},
{"component": "golang.org/x/crypto", "file": "ssh/keys.go", "lines": [668, 668], "algorithm": "Ed25519", "what": "signature", "verdict": "unreachable"},
{"component": "golang.org/x/crypto", "file": "ssh/keys.go", "lines": [764, 764], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "golang.org/x/crypto", "file": "ssh/keys.go", "lines": [601, 601], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "golang.org/x/crypto", "file": "ssh/keys.go", "lines": [1725, 1725], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "golang.org/x/crypto", "file": "ssh/kex.go", "lines": [226, 226], "algorithm": "ECDH", "what": "key-generation", "verdict": "unreachable"},
{"component": "golang.org/x/crypto", "file": "ssh/mac.go", "lines": [79, 82], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "golang.org/x/crypto", "file": "acme/autocert/autocert.go", "lines": [636, 636], "algorithm": "RSA", "what": "key-generation", "verdict": "unreachable"},
{"component": "golang.org/x/crypto", "file": "acme/autocert/autocert.go", "lines": [638, 638], "algorithm": "ECDSA", "what": "key-generation", "verdict": "unreachable"},
{"component": "golang.org/x/crypto", "file": "acme/acme.go", "lines": [787, 787], "algorithm": "ECDSA", "what": "key-generation", "verdict": "unreachable"},
{"component": "golang.org/x/crypto", "file": "nacl/sign/sign.go", "lines": [44, 44], "algorithm": "Ed25519", "what": "signature", "verdict": "unreachable"},
{"component": "golang.org/x/crypto", "file": "nacl/box/box.go", "lines": [82, 82], "algorithm": "X25519", "what": "key-exchange", "verdict": "unreachable"},
{"component": "golang.org/x/crypto", "file": "curve25519/curve25519.go", "lines": [39, 39], "algorithm": "X25519", "what": "key-exchange", "verdict": "unreachable"},
{"component": "golang.org/x/crypto", "file": "otr/otr.go", "lines": [1242, 1242], "algorithm": "DSA", "what": "signature", "verdict": "unreachable"},
{"component": "golang.org/x/crypto", "file": "otr/otr.go", "lines": [1232, 1232], "algorithm": "DSA", "what": "signature", "verdict": "unreachable"},
{"component": "golang.org/x/crypto", "file": "pkcs12/pbkdf.go", "lines": [19, 19], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```