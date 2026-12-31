Of the 36 uses I found, 13 are reachable from `app/cmd/memos`. The other 23 are never called. I couldn't run a call-graph tool because there is no `go` binary here. I traced paths by hand through imports and source, and I used the inventory only as a second pass.

The app signs and verifies its own JWTs with HS256 only (`server/auth/token.go`), which is HMAC. That is why every RSA, ECDSA and Ed25519 path in `golang-jwt` is unreachable. The app also doesn't call `uuid.NewSHA1` or `uuid.NewMD5` from `google/uuid`.

**Reachable**
- **`shortuuid`:** `importedUID` calls `shortuuid.NewWithNamespace`, which reaches the SHA-1 in `hashedUUID`.
- **`lib/pq`:** the PostgreSQL password handshake calls `md5s`, which hashes with MD5.
- **`go-sql-driver/mysql`:**
  - The native-password scramble uses SHA-1.
  - The caching-sha2 password exchange encrypts the password with RSA-OAEP using SHA-1.
  - The server RSA public key is parsed with `ParsePKIXPublicKey`.
  - MariaDB Ed25519 auth is in `authEd25519`.
- **AWS SDK:**
  - The S3 checksum hash can be SHA-1 (`NewAlgorithmHash`).
  - The SSO token cache path is hashed with SHA-1.
  - The login DPoP token is signed with ECDSA P-256.
  - SigV4a derives an ECDSA P-256 key.
- **`cloud.google.com/go/auth`:** `internal.go` parses PKCS1 (RSA) and EC private keys.

The AWS and Google paths run only if the config selects them (SSO or login credentials, multi-region S3, a service-account key). I counted them as reachable because the call path exists in the source. Treat these as the least certain.

**Unreachable**
- **`golang-jwt/jwt`:** RSA, RSA-PSS, ECDSA and Ed25519 sign and verify.
- **`google/uuid`:** `NewMD5` and `NewSHA1`.
- **`oauth2/jws` and the Google ID-token validators** (`idtoken`, `auth/internal/jwt`): RSA and ECDSA verify. The inventory marks the `gofakes3` hashes reachable, but only test code imports that package, so I counted them unreachable.
- **AWS SDK:** ECDSA verify in v4a, the checksum MD5 helper, and the test-only RSA key generation in `awstesting`.
- **`smithy-go`:** the MD5 content checksum. The app's S3 calls don't use it.
- **WebSocket accept-key SHA-1:** `coder/websocket`, `gorilla/websocket` and `x/net/websocket`.
- **`enterprise-certificate-proxy`:** the PKCS#11 RSA-OAEP and SHA-1 code.
- **`gofakes3`:** its MD5, SHA-1 and SHA-256 hashes.

I left out `x/crypto/bcrypt` (Blowfish) because it isn't one of the algorithms you asked about. I also left out TLS handshakes for the same reason.

```json
{"claims": [
{"component":"github.com/lithammer/shortuuid/v4","file":"shortuuid.go","lines":[72,72],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/lib/pq","file":"conn.go","lines":[1482,1482],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql","file":"auth.go","lines":[169,169],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql","file":"auth.go","lines":[227,228],"algorithm":"RSA","what":"public-key-encryption","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql","file":"auth.go","lines":[227,227],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql","file":"auth.go","lines":[434,434],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql","file":"auth.go","lines":[466,466],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql","file":"auth.go","lines":[236,262],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/service/internal/checksum","file":"algorithms.go","lines":[98,98],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/credentials","file":"ssocreds/sso_cached_token.go","lines":[32,32],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/credentials","file":"logincreds/dpop.go","lines":[65,65],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/internal/v4a","file":"v4a.go","lines":[146,149],"algorithm":"ECDSA","what":"key-generation","verdict":"reachable"},
{"component":"cloud.google.com/go/auth","file":"internal/internal.go","lines":[91,91],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"cloud.google.com/go/auth","file":"internal/internal.go","lines":[92,92],"algorithm":"ECDSA","what":"key","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa.go","lines":[65,65],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa.go","lines":[88,88],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa_pss.go","lines":[103,103],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa_pss.go","lines":[127,127],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ecdsa.go","lines":[83,83],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ecdsa.go","lines":[111,111],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ed25519.go","lines":[49,49],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"github.com/google/uuid","file":"hash.go","lines":[50,50],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/uuid","file":"hash.go","lines":[58,58],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/oauth2","file":"jws/jws.go","lines":[160,160],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/oauth2","file":"jws/jws.go","lines":[179,179],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth","file":"credentials/idtoken/validate.go","lines":[207,207],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth","file":"credentials/idtoken/validate.go","lines":[242,242],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth","file":"internal/jwt/jwt.go","lines":[195,195],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth","file":"internal/jwt/jwt.go","lines":[202,202],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"google.golang.org/api","file":"idtoken/validate.go","lines":[206,206],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"google.golang.org/api","file":"idtoken/validate.go","lines":[234,234],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2/internal/v4a","file":"internal/crypto/ecc.go","lines":[70,70],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2/service/internal/checksum","file":"algorithms.go","lines":[165,165],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/aws/smithy-go","file":"transport/http/md5_checksum.go","lines":[13,13],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2","file":"internal/awstesting/certificate_utils.go","lines":[82,82],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2","file":"internal/awstesting/certificate_utils.go","lines":[133,133],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/coder/websocket","file":"accept.go","lines":[373,373],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/gorilla/websocket","file":"util.go","lines":[20,20],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/net","file":"websocket/hybi.go","lines":[391,391],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/googleapis/enterprise-certificate-proxy","file":"internal/signer/linux/pkcs11/pkcs11.go","lines":[241,241],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"github.com/googleapis/enterprise-certificate-proxy","file":"internal/signer/linux/pkcs11/pkcs11.go","lines":[254,254],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/johannesboyne/gofakes3","file":"backend/s3mem/backend.go","lines":[274,274],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/johannesboyne/gofakes3","file":"chunk.go","lines":[72,72],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/johannesboyne/gofakes3","file":"hash.go","lines":[41,41],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/johannesboyne/gofakes3","file":"uploader.go","lines":[393,393],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/johannesboyne/gofakes3","file":"uploader.go","lines":[455,455],"algorithm":"MD5","what":"hash","verdict":"unreachable"}
]}
```