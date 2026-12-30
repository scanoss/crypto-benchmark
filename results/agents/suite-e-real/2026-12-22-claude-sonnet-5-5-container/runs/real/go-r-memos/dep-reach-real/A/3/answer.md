I couldn't build a call graph because there's no Go toolchain here. I traced reachability by hand from `app/cmd/memos` (server, stores, S3 storage, AI providers, auth) through the dependency imports and call sites. The "reachable" and "unreachable" verdicts therefore rest on that manual trace.

**Reachable**
- **`lithammer/shortuuid`:** `shortuuid.NewWithNamespace` is called from `app/server/api/user_service_memo_import.go:78`. It uses SHA-1 (`shortuuid.go:72-75`).
- **`lib/pq`:** the Postgres driver is opened with `sql.Open("postgres", …)`. Its MD5 password hash is at `conn.go:1482-1484`.
- **`go-sql-driver/mysql`:** the MySQL driver is opened with `sql.Open("mysql", …)`.
  - SHA-1 password scramble: `auth.go:168-175`.
  - RSA-OAEP password encryption (with SHA-1): `auth.go:227-228`.
  - Parsing the server's RSA public key: `auth.go:433-438`.
  - Ed25519 authentication, as an authentication-plugin branch: `auth.go:232-266`.
- **`aws-sdk-go-v2`:** `provider/storage/s3` calls `config.LoadDefaultConfig` and `s3.NewFromConfig`.
  - SSO cache file name hashed with SHA-1: `ssocreds/sso_cached_token.go:32-35`.
  - ECDSA P-256 signing of the DPoP token: `logincreds/dpop.go:65`.
  - SHA-1 checksum algorithm: `service/internal/checksum/algorithms.go:98`.
  - SigV4a ECDSA key derivation: `internal/v4a/v4a.go:146-150`.
  - SigV4a ECDSA signing: `internal/v4a/v4a.go:480`.

**Unreachable**
- **`golang-jwt/jwt`:** the app only ever signs and verifies HS256 (`server/auth/token.go`). So the RSA, RSA-PSS, ECDSA and Ed25519 methods are never called: `rsa.go:65,88`, `rsa_pss.go:103,127`, `ecdsa.go:83,111`, `ed25519.go:49`.
- **`google/uuid`:** `NewMD5` and `NewSHA1` have no callers (`hash.go:50,58`).
- **AWS and smithy MD5:** `computeMD5Checksum` has no caller in the AWS checksum package (`algorithms.go:165`). In smithy-go, `AddContentChecksumMiddleware` is never called, so `md5_checksum.go:13` isn't run. The SigV4a ECDSA verify at `ecc.go:70` also has no caller.
- **Google auth and idtoken:** nothing reachable imports the idtoken packages. Those are `cloud.google.com/go/auth` `validate.go:207,242`, `google.golang.org/api` `idtoken/validate.go:206,234`, and `cloud.google.com/go/auth` `internal/jwt/jwt.go:195,202` (`VerifyJWS`, called only by idtoken).
- **WebSocket libraries:**
  - `genai`'s `Live.Connect` is the only path to gorilla's `computeAcceptKey`, and the app never calls it (`gorilla/websocket` `util.go:20`).
  - `coder/websocket` `accept.go:373` is only reachable through the OpenAI websocket packages, which the app doesn't use.
  - Nothing imports `x/net/websocket` (`hybi.go:391`) or `xsrftoken` (`xsrf.go:47`).
- **`x/oauth2` jws:** the app only uses the root `oauth2` package, so `jws.go:160,179` are never run.
- **`enterprise-certificate-proxy`** PKCS#11 signer: `pkcs11.go:241,254`.
- **`golang.org/x/crypto`:** the app only imports `bcrypt` from it. The `ssh`, `acme`, `curve25519` and `ed25519` packages are never imported by reachable code.

**Not claimed**
- `cloud.google.com/go/auth` `auth.go:559` (`EncodeJWS`) signs through a `crypto.Signer`, so it doesn't fix an algorithm.
- TLS contexts and bare curve or type references (for example `elliptic.P256()` at `v4a.go:60`) aren't scored as uses.
- I didn't list the `golang-jwt` key-parsing helpers, `oauth2/internal` `ParseKey`, or the `s2a-go` RSA-PSS option types.

```json
{"claims": [
{"component":"github.com/lithammer/shortuuid/v4","file":"shortuuid.go","lines":[72,75],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/lib/pq","file":"conn.go","lines":[1482,1484],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql","file":"auth.go","lines":[168,175],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql","file":"auth.go","lines":[227,228],"algorithm":"RSA","what":"public-key-encryption","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql","file":"auth.go","lines":[433,438],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql","file":"auth.go","lines":[232,266],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/credentials","file":"ssocreds/sso_cached_token.go","lines":[32,35],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/credentials","file":"logincreds/dpop.go","lines":[65,65],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/service/internal/checksum","file":"algorithms.go","lines":[98,98],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/internal/v4a","file":"v4a.go","lines":[146,150],"algorithm":"ECDSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/internal/v4a","file":"v4a.go","lines":[480,480],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/internal/v4a","file":"internal/crypto/ecc.go","lines":[70,70],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2/service/internal/checksum","file":"algorithms.go","lines":[165,165],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/aws/smithy-go","file":"transport/http/md5_checksum.go","lines":[13,13],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa.go","lines":[65,65],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa.go","lines":[88,88],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa_pss.go","lines":[103,103],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa_pss.go","lines":[127,127],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ecdsa.go","lines":[83,83],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ecdsa.go","lines":[111,111],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ed25519.go","lines":[49,49],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"github.com/google/uuid","file":"hash.go","lines":[50,50],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/uuid","file":"hash.go","lines":[58,58],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth","file":"credentials/idtoken/validate.go","lines":[207,207],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth","file":"credentials/idtoken/validate.go","lines":[242,242],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth","file":"internal/jwt/jwt.go","lines":[195,195],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth","file":"internal/jwt/jwt.go","lines":[202,202],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"google.golang.org/api","file":"idtoken/validate.go","lines":[206,206],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"google.golang.org/api","file":"idtoken/validate.go","lines":[234,234],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/gorilla/websocket","file":"util.go","lines":[20,22],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/coder/websocket","file":"accept.go","lines":[373,375],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/net","file":"websocket/hybi.go","lines":[391,393],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/net","file":"xsrftoken/xsrf.go","lines":[47,47],"algorithm":"SHA-1","what":"mac","verdict":"unreachable"},
{"component":"golang.org/x/oauth2","file":"jws/jws.go","lines":[160,160],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/oauth2","file":"jws/jws.go","lines":[179,179],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/googleapis/enterprise-certificate-proxy","file":"internal/signer/linux/pkcs11/pkcs11.go","lines":[241,241],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"curve25519/curve25519.go","lines":[39,39],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"curve25519/curve25519.go","lines":[78,78],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ed25519/ed25519.go","lines":[51,51],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ed25519/ed25519.go","lines":[65,65],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ed25519/ed25519.go","lines":[71,71],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[601,601],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[668,668],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[764,764],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[911,911],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[1022,1022],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[1725,1725],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/kex.go","lines":[226,226],"algorithm":"ECDH","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/kex.go","lines":[337,337],"algorithm":"ECDH","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/kex.go","lines":[474,474],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/kex.go","lines":[507,507],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/kex.go","lines":[551,551],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/mlkem.go","lines":[65,65],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/mlkem.go","lines":[122,122],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"acme/autocert/autocert.go","lines":[636,636],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"acme/autocert/autocert.go","lines":[638,638],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"acme/autocert/autocert.go","lines":[940,940],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"acme/acme.go","lines":[787,787],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"}
]}
```