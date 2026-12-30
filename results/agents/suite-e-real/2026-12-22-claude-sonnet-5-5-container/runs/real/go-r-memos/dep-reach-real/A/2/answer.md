I traced reachability by hand. The sandbox has no Go toolchain, so I couldn't build a call graph. I read each dependency's source and checked which of its entry points the application imports and calls.

**Reachable**
- **`github.com/lithammer/shortuuid/v4`** (`shortuuid.go:72`): SHA-1 in `hashedUUID`. The app calls `shortuuid.NewWithNamespace` in `user_service_memo_import.go:78`.
- **`github.com/lib/pq`** (`conn.go:1482`): MD5 password hashing in `md5s`. `auth()` calls it at line 1308. The app imports the Postgres driver in `store/db/postgres`.
- **`github.com/go-sql-driver/mysql`** (`auth.go:169`, `auth.go:227-228`): SHA-1 in `scramblePassword`, and RSA-OAEP encryption of the password in `encryptPassword`. The app opens MySQL through `store/db/mysql`.
- **`aws-sdk-go-v2/service/internal/checksum`** (`algorithms.go:98`): SHA-1 in `NewAlgorithmHash`. This is used by the S3 client in `provider/storage/s3`.
- **`aws-sdk-go-v2/credentials`** (`ssocreds/sso_cached_token.go:32`): SHA-1 for the SSO token cache file name. `config.LoadDefaultConfig` reaches it statically through `config/resolve_credentials.go`. The app passes static credentials, so at runtime it probably never takes this path.
- **`aws-sdk-go-v2/credentials`** (`logincreds/dpop.go:65`): ECDSA signing in `mkdpop`, reached through the same config loading. It has the same caveat.

**Unreachable**
- **`golang-jwt/jwt/v5`:** The app uses HS256 only (`server/auth/token.go`). Its key function rejects any other algorithm before `Verify` runs, so the RSA, RSA-PSS, ECDSA and Ed25519 signing methods are never called. The key-parsing helpers in the `*_utils.go` files are never called either.
- **`google/uuid`** (`hash.go:50`, `hash.go:58`): `NewMD5` and `NewSHA1` are not called. `shortuuid` has its own SHA-1 and otherwise uses random UUIDs.
- **AWS MD5 and SigV4a:**
  - `checksum/algorithms.go:165` has `computeMD5Checksum`, which nothing calls.
  - `smithy-go` `md5_checksum.go:13` is only used by `AddContentChecksumMiddleware`, which no dependency calls.
  - `internal/v4a/internal/crypto/ecc.go:70` has `VerifySignature`, which nothing calls.
- **Google auth and OAuth2 libraries** (`cloud.google.com/go/auth` `internal/jwt` and `idtoken`, `google.golang.org/api/idtoken`, `golang.org/x/oauth2/jws`): The app only uses the Gemini API backend and plain OAuth2 code exchange. It never reaches the Vertex, service-account or ID-token verification code.
- **Websocket servers:** `coder/websocket` `accept.go:373`, `gorilla/websocket` `util.go:20` and `x/net/websocket` `hybi.go:391` all use SHA-1 for the handshake accept key. They are server-side code, and the app doesn't call them.
- **`x/crypto` curve25519 and ed25519:** Nothing the app reaches imports these.

I didn't list the other `x/crypto` packages (`ssh`, `acme`, `ocsp`, `pkcs12`, `nacl`), `enterprise-certificate-proxy` or `edwards25519`. Nothing the app reaches imports them, so they'd all be unreachable.

```json
{"claims": [
{"component":"github.com/lithammer/shortuuid/v4","file":"shortuuid.go","lines":[72,72],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/lib/pq","file":"conn.go","lines":[1482,1482],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql","file":"auth.go","lines":[169,169],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql","file":"auth.go","lines":[227,228],"algorithm":"RSA","what":"public-key-encryption","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/service/internal/checksum","file":"algorithms.go","lines":[98,98],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/credentials","file":"ssocreds/sso_cached_token.go","lines":[32,32],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/credentials","file":"logincreds/dpop.go","lines":[65,65],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/service/internal/checksum","file":"algorithms.go","lines":[165,165],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/aws/smithy-go","file":"transport/http/md5_checksum.go","lines":[13,13],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2/internal/v4a","file":"internal/crypto/ecc.go","lines":[70,70],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa.go","lines":[65,65],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa.go","lines":[88,88],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa_pss.go","lines":[103,103],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa_pss.go","lines":[127,127],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ecdsa.go","lines":[83,83],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ecdsa.go","lines":[111,111],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ed25519.go","lines":[49,49],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa_utils.go","lines":[27,28],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa_utils.go","lines":[90,94],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ecdsa_utils.go","lines":[27,28],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ecdsa_utils.go","lines":[54,55],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ed25519_utils.go","lines":[28,28],"algorithm":"Ed25519","what":"key","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ed25519_utils.go","lines":[53,53],"algorithm":"Ed25519","what":"key","verdict":"unreachable"},
{"component":"github.com/google/uuid","file":"hash.go","lines":[50,50],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/uuid","file":"hash.go","lines":[58,58],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth","file":"credentials/idtoken/validate.go","lines":[207,207],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth","file":"credentials/idtoken/validate.go","lines":[242,242],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth","file":"internal/jwt/jwt.go","lines":[195,195],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth","file":"internal/jwt/jwt.go","lines":[202,202],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"google.golang.org/api","file":"idtoken/validate.go","lines":[206,206],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"google.golang.org/api","file":"idtoken/validate.go","lines":[234,234],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/oauth2","file":"jws/jws.go","lines":[160,160],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/oauth2","file":"jws/jws.go","lines":[179,179],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/coder/websocket","file":"accept.go","lines":[373,373],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/gorilla/websocket","file":"util.go","lines":[20,20],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/net","file":"websocket/hybi.go","lines":[391,391],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"curve25519/curve25519.go","lines":[39,39],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"curve25519/curve25519.go","lines":[78,78],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ed25519/ed25519.go","lines":[51,51],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ed25519/ed25519.go","lines":[65,65],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ed25519/ed25519.go","lines":[71,71],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"}
]}
```