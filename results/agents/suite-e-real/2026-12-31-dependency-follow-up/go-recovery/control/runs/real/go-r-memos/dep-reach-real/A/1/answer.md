Nothing here was built or run. There is no Go toolchain, so I traced call paths by hand from `app/cmd/memos`, using source reads and greps of the dependency code. Some verdicts are judgement calls, and I list them below.

**Reachable**
- **`shortuuid` (SHA-1):** the app calls `shortuuid.NewWithNamespace`, which reaches `hashedUUID`, and that uses SHA-1 (`shortuuid.go:72`).
- **`lib/pq` (MD5):** `store/db/postgres` imports the driver. Its MD5 password handshake is at `conn.go:1482`.
- **`go-sql-driver/mysql` (SHA-1, RSA):** `store/db/mysql` imports the driver. It does SHA-1 password scrambling (`auth.go:169`) and RSA-OAEP password encryption with a SHA-1 hash (`auth.go:227-228`). It also parses the server's RSA public key (`auth.go:434`, `auth.go:466`).
- **`aws-sdk-go-v2/service/internal/checksum` (SHA-1):** S3 PutObject and GetObject run the input-checksum middleware, which can hash with SHA-1 (`algorithms.go:98`).

**Unreachable**
- **`golang-jwt`:** `server/auth/token.go` only signs with HS256, and its key function rejects any other algorithm before verification. So the RSA, RSA-PSS, ECDSA and Ed25519 sign and verify code never runs, and neither do the PEM key parsers.
- **AWS MD5:** the Content-MD5 code in `checksum/algorithms.go` and `smithy-go` is only added for S3 operations that require it, such as DeleteObjects. The app doesn't call those.
- **AWS SSO and login credentials:** the app supplies static credentials. The SHA-1 token-cache path (`ssocreds`) and the ECDSA DPoP signing (`logincreds`) are therefore not run.
- **AWS SigV4A:** the P-256 ECDSA verify in `internal/v4a` only runs for multi-region signing.
- **Google auth stack:** the Gemini client uses the API-key backend, so the `idtoken` validators, `auth/internal/jwt`, `oauth2/jws`, `enterprise-certificate-proxy` (PKCS#11), `google.golang.org/api` and `s2a-go` are not run.
- **Websocket handshakes (SHA-1):** `gorilla/websocket` is only used by genai Live, `coder/websocket` only by the openai realtime package, and `x/net/websocket` has no caller I found.
- **`google/uuid` (MD5, SHA-1):** `NewMD5` and `NewSHA1` have no callers. `shortuuid` only calls `uuid.New`.
- **`x/crypto` (ssh, acme, curve25519, ed25519 and similar):** no code in the app or the other dependencies imports these. I did not list their individual call sites.

**Judgement calls**
- A static call-graph tool might mark some of the AWS items, and the `jwt` verify methods reached through the `SigningMethod` interface, as reachable. I judged by what actually executes.
- I left out generic certificate and PEM parsing in `lib/pq` `ssl.go`, because the call doesn't fix an algorithm.

```json
{"claims": [
{"component": "github.com/lithammer/shortuuid/v4", "file": "shortuuid.go", "lines": [72, 75], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "github.com/lib/pq", "file": "conn.go", "lines": [1482, 1484], "algorithm": "MD5", "what": "hash", "verdict": "reachable"},
{"component": "github.com/go-sql-driver/mysql", "file": "auth.go", "lines": [169, 171], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "github.com/go-sql-driver/mysql", "file": "auth.go", "lines": [227, 228], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "reachable"},
{"component": "github.com/go-sql-driver/mysql", "file": "auth.go", "lines": [434, 434], "algorithm": "RSA", "what": "key", "verdict": "reachable"},
{"component": "github.com/go-sql-driver/mysql", "file": "auth.go", "lines": [466, 466], "algorithm": "RSA", "what": "key", "verdict": "reachable"},
{"component": "github.com/aws/aws-sdk-go-v2/service/internal/checksum", "file": "algorithms.go", "lines": [98, 98], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "github.com/aws/aws-sdk-go-v2/service/internal/checksum", "file": "algorithms.go", "lines": [165, 165], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "github.com/aws/smithy-go", "file": "transport/http/md5_checksum.go", "lines": [13, 13], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "github.com/aws/aws-sdk-go-v2/credentials", "file": "ssocreds/sso_cached_token.go", "lines": [32, 32], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "github.com/aws/aws-sdk-go-v2/credentials", "file": "logincreds/dpop.go", "lines": [65, 65], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "github.com/aws/aws-sdk-go-v2/credentials", "file": "logincreds/dpop.go", "lines": [83, 83], "algorithm": "ECDSA", "what": "key", "verdict": "unreachable"},
{"component": "github.com/aws/aws-sdk-go-v2/internal/v4a", "file": "internal/crypto/ecc.go", "lines": [70, 70], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "github.com/golang-jwt/jwt/v5", "file": "rsa.go", "lines": [65, 65], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "github.com/golang-jwt/jwt/v5", "file": "rsa.go", "lines": [88, 88], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "github.com/golang-jwt/jwt/v5", "file": "rsa_pss.go", "lines": [103, 103], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "github.com/golang-jwt/jwt/v5", "file": "rsa_pss.go", "lines": [127, 127], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "github.com/golang-jwt/jwt/v5", "file": "ecdsa.go", "lines": [83, 83], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "github.com/golang-jwt/jwt/v5", "file": "ecdsa.go", "lines": [111, 111], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "github.com/golang-jwt/jwt/v5", "file": "ed25519.go", "lines": [49, 49], "algorithm": "Ed25519", "what": "signature", "verdict": "unreachable"},
{"component": "github.com/golang-jwt/jwt/v5", "file": "rsa_utils.go", "lines": [27, 27], "algorithm": "RSA", "what": "key", "verdict": "unreachable"},
{"component": "github.com/golang-jwt/jwt/v5", "file": "rsa_utils.go", "lines": [90, 90], "algorithm": "RSA", "what": "key", "verdict": "unreachable"},
{"component": "github.com/golang-jwt/jwt/v5", "file": "ecdsa_utils.go", "lines": [27, 27], "algorithm": "ECDSA", "what": "key", "verdict": "unreachable"},
{"component": "github.com/golang-jwt/jwt/v5", "file": "ecdsa_utils.go", "lines": [54, 54], "algorithm": "ECDSA", "what": "key", "verdict": "unreachable"},
{"component": "github.com/golang-jwt/jwt/v5", "file": "ed25519_utils.go", "lines": [28, 28], "algorithm": "Ed25519", "what": "key", "verdict": "unreachable"},
{"component": "github.com/golang-jwt/jwt/v5", "file": "ed25519_utils.go", "lines": [53, 53], "algorithm": "Ed25519", "what": "key", "verdict": "unreachable"},
{"component": "github.com/google/uuid", "file": "hash.go", "lines": [50, 50], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "github.com/google/uuid", "file": "hash.go", "lines": [58, 58], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "github.com/gorilla/websocket", "file": "util.go", "lines": [20, 20], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "github.com/coder/websocket", "file": "accept.go", "lines": [373, 373], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "golang.org/x/net", "file": "websocket/hybi.go", "lines": [391, 391], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "golang.org/x/oauth2", "file": "jws/jws.go", "lines": [160, 160], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "golang.org/x/oauth2", "file": "jws/jws.go", "lines": [179, 179], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "cloud.google.com/go/auth", "file": "credentials/idtoken/validate.go", "lines": [207, 207], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "cloud.google.com/go/auth", "file": "credentials/idtoken/validate.go", "lines": [242, 242], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "cloud.google.com/go/auth", "file": "internal/jwt/jwt.go", "lines": [195, 195], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "cloud.google.com/go/auth", "file": "internal/jwt/jwt.go", "lines": [202, 202], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "google.golang.org/api", "file": "idtoken/validate.go", "lines": [206, 206], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "google.golang.org/api", "file": "idtoken/validate.go", "lines": [234, 234], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "github.com/googleapis/enterprise-certificate-proxy", "file": "internal/signer/linux/pkcs11/pkcs11.go", "lines": [241, 241], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "unreachable"},
{"component": "github.com/googleapis/enterprise-certificate-proxy", "file": "internal/signer/linux/pkcs11/pkcs11.go", "lines": [254, 254], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```