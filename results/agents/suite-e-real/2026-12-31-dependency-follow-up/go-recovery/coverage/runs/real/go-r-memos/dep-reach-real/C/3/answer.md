Only 12 of the uses in this list are reachable from `app/cmd/memos`. The rest sit in code that no path from the entry point calls. I did this by hand, because there is no Go toolchain here. I built the package import graph from `cmd/memos` over `app/` and `deps/`, then checked the call path into each file that matters. I did not trace every call chain function by function.

**Reachable**
- **`lithammer/shortuuid` `shortuuid.go:72` (SHA-1):** this is `hashedUUID`, called from `NewWithNamespace`. The app calls that in `server/api/user_service_memo_import.go:78`.
- **`go-sql-driver/mysql` `auth.go`:**
  - SHA-1 password scramble at line 169.
  - RSA-OAEP password encryption with SHA-1 at lines 227–228.
  - MariaDB Ed25519 auth at lines 237–252.
  - RSA public-key parsing at lines 434 and 466.
  - The driver is imported from `store/db/mysql`. The auth method is chosen at run time, so I count all of these as reachable.
- **`lib/pq` `conn.go:1482` (MD5):** this is `md5s`, called at line 1308 for password auth.
- **`aws-sdk-go-v2/service/internal/checksum` `algorithms.go:98` (SHA-1):** this is `NewAlgorithmHash`, used by the S3 input-checksum middleware. The app calls `PutObject` and `GetObject`.
- **`aws-sdk-go-v2/credentials` `ssocreds/sso_cached_token.go:32` (SHA-1):** called from `config/resolve_credentials.go:239`.
- **`aws-sdk-go-v2/credentials` `logincreds/dpop.go:65` (ECDSA sign):** the login-credentials provider reaches it. This depends on which AWS credential source is used at run time.
- **`aws-sdk-go-v2/internal/v4a` `v4a.go:480` (ECDSA sign):** the S3 client registers the SigV4a signer. This one is a judgment call, because it only fires if SigV4a is chosen at run time.

**Unreachable**
- **`golang-jwt/jwt`:** the app only uses HS256. Its key function rejects any other algorithm before verification runs. So the RSA, RSA-PSS, ECDSA and Ed25519 sign and verify code is never executed.
- **`google/uuid` `hash.go`:** `NewMD5` and `NewSHA1` have no callers.
- **`checksum` `algorithms.go:165` and smithy-go `md5_checksum.go:13` (MD5):** neither has a caller in the reachable code.
- **`v4a` `ecc.go:70`:** `VerifySignature` has no caller.
- **`cloud.google.com/go/auth` `internal/jwt/jwt.go`:** the verify code is only used by the idtoken packages, which are not in the import graph.
- **`gofakes3`:** only `internal/testutil` imports it, so it is not in the import graph from `cmd/memos`.
- **WebSockets:** the app uses no Gemini Live or OpenAI realtime calls, so the `coder/websocket` and `gorilla/websocket` SHA-1 handshake code never runs.
- **Other packages:** `go-winio`, `testcontainers`, `protobuf` `generate-corpus`, the `enterprise-certificate-proxy` pkcs11 signer, `google.golang.org/api` idtoken, `oauth2/jws`, the `oauth2/internal` RSA key parse, `aws-sdk-go-v2/internal/awstesting`, the `go-connections` fixtures, and the whole of `x/crypto` and `x/net`'s websocket and xsrftoken. Only the `x/crypto` bcrypt, blowfish, chacha20 and hkdf packages are imported. None of them uses these algorithms.
- **`x/mod` `sumdb/note` and `filippo.io/edwards25519`:** outside the reachable set, except through the MySQL Ed25519 auth above. I did not list the `edwards25519` internals separately.

```json
{"claims": [
{"component":"github.com/lithammer/shortuuid/v4","file":"shortuuid.go","lines":[72,72],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql","file":"auth.go","lines":[169,169],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql","file":"auth.go","lines":[227,228],"algorithm":"RSA","what":"public-key-encryption","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql","file":"auth.go","lines":[237,252],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql","file":"auth.go","lines":[434,434],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql","file":"auth.go","lines":[466,466],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"github.com/lib/pq","file":"conn.go","lines":[1482,1482],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/service/internal/checksum","file":"algorithms.go","lines":[98,98],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/credentials","file":"ssocreds/sso_cached_token.go","lines":[32,32],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/credentials","file":"logincreds/dpop.go","lines":[65,65],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/internal/v4a","file":"v4a.go","lines":[480,480],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/internal/v4a","file":"internal/crypto/ecc.go","lines":[70,70],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa.go","lines":[65,65],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa.go","lines":[88,88],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa_pss.go","lines":[103,103],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa_pss.go","lines":[127,127],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ecdsa.go","lines":[83,83],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ecdsa.go","lines":[111,111],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ed25519.go","lines":[49,49],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"github.com/google/uuid","file":"hash.go","lines":[50,50],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/uuid","file":"hash.go","lines":[58,58],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2/service/internal/checksum","file":"algorithms.go","lines":[165,165],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/aws/smithy-go","file":"transport/http/md5_checksum.go","lines":[13,13],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth","file":"internal/jwt/jwt.go","lines":[195,195],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth","file":"internal/jwt/jwt.go","lines":[202,202],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth","file":"credentials/idtoken/validate.go","lines":[207,207],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth","file":"credentials/idtoken/validate.go","lines":[242,242],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"google.golang.org/api","file":"idtoken/validate.go","lines":[206,206],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"google.golang.org/api","file":"idtoken/validate.go","lines":[234,234],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/oauth2","file":"jws/jws.go","lines":[160,160],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/oauth2","file":"jws/jws.go","lines":[179,179],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/oauth2","file":"internal/oauth2.go","lines":[24,24],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"github.com/coder/websocket","file":"accept.go","lines":[373,373],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/gorilla/websocket","file":"util.go","lines":[20,20],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/johannesboyne/gofakes3","file":"hash.go","lines":[41,41],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/johannesboyne/gofakes3","file":"uploader.go","lines":[393,393],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/johannesboyne/gofakes3","file":"uploader.go","lines":[455,455],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/johannesboyne/gofakes3","file":"backend/s3mem/backend.go","lines":[274,274],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/johannesboyne/gofakes3","file":"backend/s3afero/hash.go","lines":[18,18],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/johannesboyne/gofakes3","file":"backend/s3afero/multi.go","lines":[477,477],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/johannesboyne/gofakes3","file":"backend/s3afero/single.go","lines":[206,206],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/johannesboyne/gofakes3","file":"backend/s3afero/single.go","lines":[372,372],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/johannesboyne/gofakes3","file":"backend/s3bolt/backend.go","lines":[404,404],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/johannesboyne/gofakes3","file":"chunk.go","lines":[72,72],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/microsoft/go-winio","file":"pkg/etw/provider.go","lines":[110,110],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/microsoft/go-winio","file":"pkg/guid/guid.go","lines":[68,68],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/microsoft/go-winio","file":"wim/wim.go","lines":[516,516],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/testcontainers/testcontainers-go","file":"docker_auth.go","lines":[173,173],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/googleapis/enterprise-certificate-proxy","file":"internal/signer/linux/pkcs11/pkcs11.go","lines":[254,254],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"google.golang.org/protobuf","file":"internal/cmd/generate-corpus/main.go","lines":[117,117],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/net","file":"websocket/hybi.go","lines":[391,391],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/net","file":"xsrftoken/xsrf.go","lines":[47,47],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/mod","file":"sumdb/note/note.go","lines":[269,269],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/mod","file":"sumdb/note/note.go","lines":[321,321],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"acme/acme.go","lines":[787,787],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"acme/autocert/autocert.go","lines":[636,636],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"acme/autocert/autocert.go","lines":[638,638],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"curve25519/curve25519.go","lines":[40,44],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ed25519/ed25519.go","lines":[65,65],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ed25519/ed25519.go","lines":[71,71],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"nacl/box/box.go","lines":[71,71],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"nacl/sign/sign.go","lines":[44,44],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ocsp/ocsp.go","lines":[172,172],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ocsp/ocsp.go","lines":[158,158],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"otr/otr.go","lines":[1232,1232],"algorithm":"DSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"otr/otr.go","lines":[1242,1242],"algorithm":"DSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"otr/otr.go","lines":[1278,1278],"algorithm":"DSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"pkcs12/mac.go","lines":[45,45],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[601,601],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[764,764],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[1022,1022],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[1725,1725],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/kex.go","lines":[474,474],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/mac.go","lines":[79,79],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/knownhosts/knownhosts.go","lines":[543,543],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"}
]}
```