Most of the RSA, DSA, elliptic-curve, MD5 and SHA-1 uses in the dependencies are not reachable from `app/cmd/memos`. Six are reachable, across `shortuuid`, the MySQL driver and `lib/pq`. There is no Go toolchain here, so I could not run a call-graph tool. I read the source by hand and traced each call back toward the entry point. I judged reachability by what the code actually runs, not by what a conservative static call graph would link.

**Reachable**
- **`shortuuid`:** `hashedUUID` uses SHA-1. `NewWithNamespace` calls it, and `app/server/api/user_service_memo_import.go:78` calls `NewWithNamespace`.
- **MySQL driver (`go-sql-driver/mysql`, used by `store/db/mysql`):** the authentication plugins in `auth.go` are reachable.
  - **SHA-1:** the `mysql_native_password` scramble at line 169.
  - **RSA and SHA-1:** `sha256_password` encrypts the password with RSA-OAEP and SHA-1 at lines 227–228. It parses the server's RSA public key at lines 434 and 466.
  - **Ed25519:** the `client_ed25519` plugin at lines 237–241.
- **`lib/pq`:** the MD5 password authentication in `conn.go:1482`.

**Unreachable**
- **`golang-jwt/jwt`:** the app only uses HS256. Its key check rejects any other algorithm before an RSA, ECDSA or Ed25519 `Verify` can run. So all the asymmetric code in `rsa.go`, `rsa_pss.go`, `ecdsa.go`, `ed25519.go` and the `*_utils.go` parsers is never called.
- **Google auth:**
  - **`auth/internal/jwt/jwt.go`** (the ECDSA verify) is only called from ID-token validation.
  - **`auth/internal/internal.go`** (the EC private-key parse) is only called from service-account credentials on the Vertex AI path.
  - The app builds the Gemini client with `BackendGeminiAPI`, so neither is called.
- **AWS:**
  - **S3 credentials:** the app sets static S3 credentials, so the SSO SHA-1 path and the login DPoP ECDSA path are not used.
  - **SigV4a:** the P-256 key derivation and signing in `v4a` apply only to multi-region access points. The ECDSA verify in `v4a/internal/crypto/ecc.go` has no non-test caller.
  - **MD5 and SHA-1 checksums:** the MD5 checksum helpers have no callers. The SHA-1 checksum algorithm is only used if configured, and I saw no code that configures it.
- **WebSockets:** the SHA-1 accept-key code in `coder/websocket` and `gorilla/websocket` is only used for WebSocket connections. The app has none; `genai` and `openai-go` only use WebSockets for their live and realtime APIs, which the app doesn't call.
- **`google/uuid`:** `NewMD5` and `NewSHA1` have no callers.

I left out generic `x509.ParseCertificate` calls and `crypto/tls` setup, because the call doesn't fix an algorithm. The app also imports a package named `uuid` by that bare path, which I could not match to any dependency. Its `uuid.NewV4` calls are not included.

```json
{"claims": [
{"component":"github.com/lithammer/shortuuid/v4","file":"shortuuid.go","lines":[72,72],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql","file":"auth.go","lines":[169,169],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql","file":"auth.go","lines":[227,227],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql","file":"auth.go","lines":[228,228],"algorithm":"RSA","what":"public-key-encryption","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql","file":"auth.go","lines":[237,241],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql","file":"auth.go","lines":[434,434],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql","file":"auth.go","lines":[466,466],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"github.com/lib/pq","file":"conn.go","lines":[1482,1482],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa.go","lines":[65,65],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa.go","lines":[88,88],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa_pss.go","lines":[103,103],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa_pss.go","lines":[127,127],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa_utils.go","lines":[27,28],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa_utils.go","lines":[90,94],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ecdsa.go","lines":[83,83],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ecdsa.go","lines":[111,111],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ecdsa_utils.go","lines":[27,28],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ecdsa_utils.go","lines":[54,55],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ed25519.go","lines":[49,49],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ed25519.go","lines":[73,73],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ed25519_utils.go","lines":[28,28],"algorithm":"Ed25519","what":"key","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ed25519_utils.go","lines":[53,53],"algorithm":"Ed25519","what":"key","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth","file":"internal/jwt/jwt.go","lines":[202,202],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth","file":"internal/jwt/jwt.go","lines":[195,195],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth","file":"internal/internal.go","lines":[92,92],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2/credentials","file":"logincreds/dpop.go","lines":[65,65],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2/credentials","file":"logincreds/dpop.go","lines":[83,83],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2/credentials","file":"ssocreds/sso_cached_token.go","lines":[32,32],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2/internal/v4a","file":"v4a.go","lines":[146,149],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2/internal/v4a","file":"v4a.go","lines":[480,480],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2/internal/v4a","file":"internal/crypto/ecc.go","lines":[70,70],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2/service/internal/checksum","file":"algorithms.go","lines":[98,98],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2/service/internal/checksum","file":"algorithms.go","lines":[165,165],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/aws/smithy-go","file":"transport/http/md5_checksum.go","lines":[13,13],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/coder/websocket","file":"accept.go","lines":[373,373],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/gorilla/websocket","file":"util.go","lines":[20,20],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/uuid","file":"hash.go","lines":[50,50],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/uuid","file":"hash.go","lines":[58,58],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"}
]}
```