The inventory has no Go data, so I read the dependency source. I traced reachability by hand because no `go` toolchain is available. A use counts as reachable only if the application would actually execute it with its own configuration.

**Reachable**
- **`github.com/lithammer/shortuuid/v4`**: `hashedUUID` computes SHA-1. The application calls `shortuuid.NewWithNamespace` in `server/api/user_service_memo_import.go:78`.
- **`github.com/lib/pq`**: `md5s` computes MD5 for Postgres password authentication (`conn.go:1308`). Postgres is one of the three drivers the application wires into `store/db/db.go`.
- **`github.com/go-sql-driver/mysql`**: the MySQL driver is wired in the same way, and these uses are reached during authentication:
  - SHA-1 password scrambling (`mysql_native_password`).
  - RSA-OAEP password encryption, with SHA-1 as the OAEP hash (`caching_sha2_password` and `sha256_password`).
  - Parsing of the server's RSA public key.
  - The MariaDB Ed25519 login, which uses `filippo.io/edwards25519`.

**Unreachable**
- **`golang-jwt/jwt/v5`**: the application only signs and verifies HS256. `verifyJWTKeyFunc` rejects any other algorithm, so the RSA, RSA-PSS, ECDSA and Ed25519 code never runs.
- **Websockets**: nothing in the application calls the `gorilla/websocket` or `coder/websocket` code that uses SHA-1. They are only pulled in by genai's live API and openai-go's realtime API, which the application doesn't call. The `golang.org/x/net` websocket and xsrftoken packages aren't imported by anything.
- **Google auth and `golang.org/x/oauth2`**: the ID-token validation (RSA and ECDSA verify), the `jws` RSA sign and verify, and the enterprise-certificate-proxy code are not called by the application.
- **AWS SDK**: the application uses S3 with static credentials. It sets request checksums to "when required", and it calls only PutObject, GetObject, HeadObject and DeleteObject. So these are not executed:
  - SigV4a ECDSA signing.
  - SSO SHA-1 cache key.
  - Login-credentials ECDSA signing.
  - SHA-1 checksum.
  - The MD5 checksum, which is only used by operations that require Content-MD5, such as DeleteObjects.
- **`golang.org/x/crypto`**: the application imports only `bcrypt` from it. The SSH, ACME, OCSP, PKCS#12, NaCl, OTR, ed25519 and curve25519 packages are never imported, so they are not reached.
- **`google.golang.org/protobuf`**: `generate-corpus` is a standalone `main` package.

A static call graph could mark some of the AWS, jwt and Google auth uses as reachable, because the code is reachable through interfaces and registries. I judged them by whether they would run, so I classed them unreachable. This list also isn't exhaustive. I included the main call sites in the large unreachable libraries (`x/crypto`, jwt) and left out the minor ones, such as the key-parsing helpers in jwt's `*_utils.go` files.

```json
{"claims": [
{"component":"github.com/lithammer/shortuuid/v4","file":"shortuuid.go","lines":[72,75],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/lib/pq","file":"conn.go","lines":[1482,1483],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql","file":"auth.go","lines":[169,171],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql","file":"auth.go","lines":[227,228],"algorithm":"RSA","what":"public-key-encryption","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql","file":"auth.go","lines":[227,227],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql","file":"auth.go","lines":[434,434],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql","file":"auth.go","lines":[466,466],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql","file":"auth.go","lines":[237,241],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql","file":"auth.go","lines":[247,262],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa.go","lines":[65,65],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa.go","lines":[88,88],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa_pss.go","lines":[103,103],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa_pss.go","lines":[127,127],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa_utils.go","lines":[90,90],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ecdsa.go","lines":[83,83],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ecdsa.go","lines":[111,111],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ecdsa_utils.go","lines":[27,27],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ecdsa_utils.go","lines":[54,54],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ed25519.go","lines":[49,49],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ed25519.go","lines":[73,73],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ed25519_utils.go","lines":[53,53],"algorithm":"Ed25519","what":"key","verdict":"unreachable"},
{"component":"github.com/gorilla/websocket","file":"util.go","lines":[20,22],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/coder/websocket","file":"accept.go","lines":[373,375],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/uuid","file":"hash.go","lines":[50,50],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/uuid","file":"hash.go","lines":[58,58],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/net","file":"websocket/hybi.go","lines":[391,393],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/net","file":"xsrftoken/xsrf.go","lines":[47,47],"algorithm":"SHA-1","what":"mac","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2/service/internal/checksum","file":"algorithms.go","lines":[98,98],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2/service/internal/checksum","file":"algorithms.go","lines":[165,165],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/aws/smithy-go","file":"transport/http/md5_checksum.go","lines":[13,13],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2/credentials","file":"ssocreds/sso_cached_token.go","lines":[32,32],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2/credentials","file":"logincreds/dpop.go","lines":[65,65],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2/internal/v4a","file":"v4a.go","lines":[107,152],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2/internal/v4a","file":"internal/crypto/ecc.go","lines":[62,70],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/oauth2","file":"jws/jws.go","lines":[160,160],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/oauth2","file":"jws/jws.go","lines":[179,179],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/oauth2","file":"internal/oauth2.go","lines":[25,27],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth","file":"credentials/idtoken/validate.go","lines":[207,207],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth","file":"credentials/idtoken/validate.go","lines":[242,242],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth","file":"internal/jwt/jwt.go","lines":[195,195],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth","file":"internal/jwt/jwt.go","lines":[202,202],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"google.golang.org/api","file":"idtoken/validate.go","lines":[206,206],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"google.golang.org/api","file":"idtoken/validate.go","lines":[234,234],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/googleapis/enterprise-certificate-proxy","file":"internal/signer/linux/pkcs11/pkcs11.go","lines":[241,241],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"github.com/googleapis/enterprise-certificate-proxy","file":"internal/signer/linux/pkcs11/pkcs11.go","lines":[254,254],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/googleapis/enterprise-certificate-proxy","file":"client/client.go","lines":[197,197],"algorithm":"unknown","what":"key","verdict":"unreachable"},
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
{"component":"golang.org/x/crypto","file":"acme/acme.go","lines":[787,787],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"pkcs12/pbkdf.go","lines":[19,19],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"nacl/sign/sign.go","lines":[31,31],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"nacl/sign/sign.go","lines":[44,44],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"nacl/sign/sign.go","lines":[61,61],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"nacl/box/box.go","lines":[82,82],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ed25519/ed25519.go","lines":[51,51],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ed25519/ed25519.go","lines":[65,65],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ed25519/ed25519.go","lines":[71,71],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"curve25519/curve25519.go","lines":[39,39],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"curve25519/curve25519.go","lines":[78,78],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"otr/otr.go","lines":[1232,1232],"algorithm":"DSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"otr/otr.go","lines":[1242,1242],"algorithm":"DSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"otr/otr.go","lines":[1275,1278],"algorithm":"DSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"otr/otr.go","lines":[1086,1086],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"otr/otr.go","lines":[1221,1221],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"x509roots/nss/parser.go","lines":[99,99],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"}
]}
```