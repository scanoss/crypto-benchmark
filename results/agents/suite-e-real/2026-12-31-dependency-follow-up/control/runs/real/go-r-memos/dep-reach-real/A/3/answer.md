Of the 41 uses below, 12 are reachable from `app/cmd/memos` and 29 are not. The list is not exhaustive. I did not itemise `x/crypto/ssh`, `x/crypto/acme`, `pkcs12` or `ocsp`, or the generated Google API code. I expect the SSH and ACME packages to be unreachable, because they aren't in the import set.

I had no Go toolchain, so I couldn't build a call graph. I built the package import closure from `cmd/memos`. Where a package was in the closure, I traced callers by hand through the source. The "reachable" verdicts are static: a call path exists in the code, and I did not run the application.

**Reachable**
- **`lib/pq`:** `conn.go:1482` is MD5, used for the Postgres md5 password handshake at line 1308.
- **`shortuuid`:** `shortuuid.go:72` is SHA-1. The app calls `NewWithNamespace`, which reaches it.
- **`go-sql-driver/mysql` `auth.go`:**
  - Lines 169–171 are the SHA-1 `scramblePassword`.
  - Lines 227–228 are RSA-OAEP with SHA-1.
  - Lines 434 and 466 parse a server RSA public key.
  - Lines 236–266 are the MariaDB Ed25519 authentication, built on `filippo.io/edwards25519`.
- **AWS checksum:** `service/internal/checksum` `algorithms.go:98` is SHA-1, reached through the S3 PutObject checksum middleware.
- **AWS config:** `ssocreds/sso_cached_token.go:32` is SHA-1. `config.LoadDefaultConfig` reaches it.
- **AWS login credentials:** `logincreds/dpop.go:65` is ECDSA signing and line 83 is an EC private-key parse. `config.LoadDefaultConfig` reaches both.
- **AWS SigV4a:** `internal/v4a` `v4a.go:480` is ECDSA signing. The S3 SigV4a signer wrapper reaches it.
- **`enterprise-certificate-proxy`:** `client/client.go:197` parses a PKIX public key. It is reached statically through `genai.NewClient`, then `httptransport`, then the `cba` and enterprise-cert provider code in `cloud.google.com/go/auth`.

**Unreachable**
- **`golang-jwt/jwt/v5`:** The app only issues and checks HS256, and its key function rejects any other algorithm before verification. That makes these unreachable, though a purely static call graph might still count them as reachable.
  - `rsa.go:65,88`
  - `rsa_pss.go:103,127`
  - `ecdsa.go:83,111`
  - `ed25519.go:49`
  - The key parsers in `rsa_utils.go`, `ecdsa_utils.go` and `ed25519_utils.go`
- **`google/uuid` `hash.go`:** `NewMD5` (line 50) and `NewSHA1` (line 58) have no callers.
- **`smithy-go` `md5_checksum.go:13`:** `AddContentChecksumMiddleware` is never called.
- **AWS checksum `algorithms.go:165`:** MD5, and `computeMD5Checksum` has no callers.
- **`v4a` `internal/crypto/ecc.go:70`:** ECDSA verify with no callers.
- **`cloud.google.com/go/auth`:** `internal/jwt/jwt.go:195,202` (RSA and ECDSA verify). Only the `idtoken` package calls them, and it isn't in the closure. The same holds for `idtoken/validate.go:207,242`.
- **`google.golang.org/api` `idtoken/validate.go:206,234`:** Not in the closure.
- **`gorilla/websocket` `util.go:20` and `coder/websocket` `accept.go:373`:** SHA-1 for the WebSocket accept key. The app never calls the genai Live or OpenAI realtime/live dial paths that use them.
- **`x/net/websocket` `hybi.go:391`:** Not in the closure.
- **`x/oauth2` `jws/jws.go:160,179`:** Not in the closure.
- **`enterprise-certificate-proxy` `pkcs11.go:241,254`:** Not in the closure.
- **`x/crypto`:** None of these packages is in the closure.
  - `ed25519.go:51,59,65,71`
  - `nacl/sign/sign.go:31,44,61`
  - `nacl/box/box.go:71,82`
  - `curve25519.go:39,78`
  - `otr/otr.go:1086,1221` (SHA-1) and `otr/otr.go:1232,1242,1275,1278` (DSA)

```json
{"claims": [
{"component":"github.com/lib/pq","file":"conn.go","lines":[1482,1482],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"github.com/lithammer/shortuuid/v4","file":"shortuuid.go","lines":[72,72],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql","file":"auth.go","lines":[169,171],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql","file":"auth.go","lines":[227,228],"algorithm":"RSA","what":"public-key-encryption","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql","file":"auth.go","lines":[434,434],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql","file":"auth.go","lines":[466,466],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql","file":"auth.go","lines":[236,266],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/service/internal/checksum","file":"algorithms.go","lines":[98,98],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/credentials","file":"ssocreds/sso_cached_token.go","lines":[32,32],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/credentials","file":"logincreds/dpop.go","lines":[65,65],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/credentials","file":"logincreds/dpop.go","lines":[83,83],"algorithm":"ECDSA","what":"key","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/internal/v4a","file":"v4a.go","lines":[480,480],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/googleapis/enterprise-certificate-proxy","file":"client/client.go","lines":[197,197],"algorithm":"unknown","what":"key","verdict":"reachable"},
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
{"component":"github.com/aws/smithy-go","file":"transport/http/md5_checksum.go","lines":[13,13],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2/service/internal/checksum","file":"algorithms.go","lines":[165,165],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2/internal/v4a","file":"internal/crypto/ecc.go","lines":[70,70],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth","file":"internal/jwt/jwt.go","lines":[195,195],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth","file":"internal/jwt/jwt.go","lines":[202,202],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth","file":"credentials/idtoken/validate.go","lines":[207,207],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth","file":"credentials/idtoken/validate.go","lines":[242,242],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"google.golang.org/api","file":"idtoken/validate.go","lines":[206,206],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"google.golang.org/api","file":"idtoken/validate.go","lines":[234,234],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/gorilla/websocket","file":"util.go","lines":[20,20],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/coder/websocket","file":"accept.go","lines":[373,373],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/net","file":"websocket/hybi.go","lines":[391,391],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/oauth2","file":"jws/jws.go","lines":[160,160],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/oauth2","file":"jws/jws.go","lines":[179,179],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/googleapis/enterprise-certificate-proxy","file":"internal/signer/linux/pkcs11/pkcs11.go","lines":[241,241],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"github.com/googleapis/enterprise-certificate-proxy","file":"internal/signer/linux/pkcs11/pkcs11.go","lines":[254,254],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ed25519/ed25519.go","lines":[51,51],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ed25519/ed25519.go","lines":[65,65],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ed25519/ed25519.go","lines":[71,71],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"nacl/sign/sign.go","lines":[31,31],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"nacl/sign/sign.go","lines":[44,44],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"nacl/sign/sign.go","lines":[61,61],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"nacl/box/box.go","lines":[71,71],"algorithm":"X25519","what":"key","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"nacl/box/box.go","lines":[82,82],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"curve25519/curve25519.go","lines":[39,39],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"curve25519/curve25519.go","lines":[78,78],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"otr/otr.go","lines":[1086,1086],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"otr/otr.go","lines":[1221,1221],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"otr/otr.go","lines":[1232,1232],"algorithm":"DSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"otr/otr.go","lines":[1242,1242],"algorithm":"DSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"otr/otr.go","lines":[1275,1275],"algorithm":"DSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"otr/otr.go","lines":[1278,1278],"algorithm":"DSA","what":"key-generation","verdict":"unreachable"}
]}
```