This is a manual analysis, not a tool-generated call graph. No Go toolchain was available. I used a package-level import graph from `app/cmd/memos`, then read each candidate call to see whether the application's code can reach it. The npm findings in the inventory are front-end packages and are out of scope.

**Reachable**
- `lib/pq` `md5s` does MD5 for PostgreSQL password authentication. The app's postgres store uses this driver.
- `shortuuid` `hashedUUID` does SHA-1. The app calls `shortuuid.NewWithNamespace` in `server/api/user_service_memo_import.go:78`.
- `go-sql-driver/mysql` is used by the app's mysql store. It has four reachable uses:
  - SHA-1 password scrambling.
  - RSA-OAEP password encryption with SHA-1, plus parsing the server's RSA public key.
  - MariaDB Ed25519 authentication, which uses `edwards25519` for the curve operations.
- The AWS S3 client is built in `provider/storage/s3/s3.go`. Its reachability is only statically derived, because the app passes static credentials. That would skip the SSO and login credential providers at runtime, but a call path to them still exists in the code. I counted these as reachable:
  - SHA-1 in `ssocreds` `StandardCachedTokenFilepath`, called from the config package.
  - ECDSA DPoP signing in `logincreds`.
  - SHA-1 in the checksum `NewAlgorithmHash`.
  - SigV4a ECDSA key derivation and signing, since the s3 client registers the SigV4a scheme.

**Unreachable**
- `golang-jwt/jwt/v5` RSA, RSA-PSS, ECDSA and Ed25519 signing, verifying and key parsing. The app signs and verifies only HS256, and its key function rejects any other algorithm.
- `google/uuid` `NewMD5` and `NewSHA1`. Nothing calls them, because `shortuuid` has its own hash.
- `smithy-go` `computeMD5Checksum`. Its only caller, `AddContentChecksumMiddleware`, is never called by the S3 operations the app uses.
- The checksum module's `computeMD5Checksum` has no callers.
- `coder/websocket` and `gorilla/websocket` SHA-1 accept key. The only importers are the OpenAI and genai websocket and live code, and the app never calls that.
- `cloud.google.com/go/auth/internal/jwt` `VerifyJWS`, called only from `idtoken`, which the app doesn't import.
- `oauth2` `internal.ParseKey`, called only from `oauth2/google` and `oauth2/jwt`, which the app doesn't import.

I left out three kinds of match because they are not crypto calls: type switches and type assertions in `s2a-go` and `enterprise-certificate-proxy`, and the `rsa.PublicKey` struct in the mysql `dsn.go`. I also found no `x/crypto/ssh`, `acme`, `curve25519` or `ed25519` packages in the app's import graph, so they are not reported.

```json
{"claims": [
{"component":"github.com/lib/pq@v1.12.3","file":"conn.go","lines":[1481,1485],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"github.com/lithammer/shortuuid/v4@v4.3.0","file":"shortuuid.go","lines":[72,75],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql@v1.10.2","file":"auth.go","lines":[169,171],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql@v1.10.2","file":"auth.go","lines":[227,228],"algorithm":"RSA","what":"public-key-encryption","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql@v1.10.2","file":"auth.go","lines":[227,227],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql@v1.10.2","file":"auth.go","lines":[433,438],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql@v1.10.2","file":"auth.go","lines":[232,262],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/credentials@v1.21.4","file":"ssocreds/sso_cached_token.go","lines":[32,32],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/credentials@v1.21.4","file":"logincreds/dpop.go","lines":[65,65],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/service/internal/checksum@v1.11.14","file":"algorithms.go","lines":[98,98],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/internal/v4a@v1.5.13","file":"v4a.go","lines":[107,153],"algorithm":"ECDSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/internal/v4a@v1.5.13","file":"v4a.go","lines":[480,480],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/google/uuid@v1.6.0","file":"hash.go","lines":[50,50],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/uuid@v1.6.0","file":"hash.go","lines":[58,58],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/aws/smithy-go@v1.28.10","file":"transport/http/md5_checksum.go","lines":[13,13],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2/service/internal/checksum@v1.11.14","file":"algorithms.go","lines":[165,165],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/coder/websocket@v1.8.15","file":"accept.go","lines":[373,373],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/gorilla/websocket@v1.5.3","file":"util.go","lines":[20,20],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.3.1","file":"rsa.go","lines":[65,65],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.3.1","file":"rsa.go","lines":[88,88],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.3.1","file":"rsa_pss.go","lines":[103,103],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.3.1","file":"rsa_pss.go","lines":[127,127],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.3.1","file":"ecdsa.go","lines":[83,83],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.3.1","file":"ecdsa.go","lines":[111,111],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.3.1","file":"ed25519.go","lines":[49,49],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.3.1","file":"rsa_utils.go","lines":[27,28],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.3.1","file":"rsa_utils.go","lines":[90,94],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.3.1","file":"ecdsa_utils.go","lines":[27,28],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.3.1","file":"ecdsa_utils.go","lines":[54,55],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.3.1","file":"ed25519_utils.go","lines":[28,28],"algorithm":"Ed25519","what":"key","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.3.1","file":"ed25519_utils.go","lines":[53,53],"algorithm":"Ed25519","what":"key","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth@v0.23.1","file":"internal/jwt/jwt.go","lines":[194,203],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/oauth2@v0.38.0","file":"internal/oauth2.go","lines":[20,36],"algorithm":"RSA","what":"key","verdict":"unreachable"}
]}
```