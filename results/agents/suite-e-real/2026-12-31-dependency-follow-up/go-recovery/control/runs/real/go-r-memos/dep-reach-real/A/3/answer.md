Reachability here comes from reading the source, because no Go toolchain was available to build a call graph. I traced calls and imports by hand from `app/cmd/memos`. I treated calls through interfaces as reachable when the implementing type is created in package `init`.

**Reachable**
- **`github.com/lib/pq` (MD5):** `conn.go:1482` is called from the password-auth switch in `auth()` at line 1308.
- **`github.com/go-sql-driver/mysql`:**
  - `auth.go:169` is SHA-1, from `scramblePassword`.
  - `auth.go:227-228` is RSA-OAEP with SHA-1, from `encryptPassword`.
  - `auth.go:231-265` is Ed25519 via `edwards25519`, from `authEd25519`.
- **`github.com/lithammer/shortuuid/v4` (SHA-1):** `shortuuid.go:72`. The app calls `shortuuid.NewWithNamespace` in `user_service_memo_import.go`.
- **`github.com/golang-jwt/jwt/v5`:**
  - The app only uses HS256, but `ParseWithClaims` and `SignedString` call `Verify` and `Sign` through the `SigningMethod` interface. Those RSA, RSA-PSS, ECDSA and Ed25519 types are all created at package init, so I count them as reachable.
  - They are in `rsa.go`, `rsa_pss.go`, `ecdsa.go` and `ed25519.go`.
- **AWS SDK (reached through the S3 driver):**
  - `ssocreds/sso_cached_token.go:32` is SHA-1.
  - `logincreds/dpop.go:65` is ECDSA signing.
  - `checksum/algorithms.go:98` is SHA-1.
  - `v4a/v4a.go:60` is `elliptic.P256()`, which runs at init.
  - `v4a/v4a.go:149` is P-256 key derivation for SigV4a.

**Unreachable**
- **`google/uuid`:** `NewMD5` and `NewSHA1` have no caller.
- **`aws-sdk-go-v2/service/internal/checksum`:** `computeMD5Checksum` (`algorithms.go:165`) has no caller.
- **`aws/smithy-go`:** `AddContentChecksumMiddleware` has no caller, so `md5_checksum.go:13` never runs.
- **`aws-sdk-go-v2/internal/v4a`:** `VerifySignature` (`ecc.go:70`) has no caller.
- **`gorilla/websocket`, `coder/websocket`, `x/net/websocket`:** the SHA-1 handshake code is only used by genai Live, openai realtime, or nothing. The app calls none of them.
- **`cloud.google.com/go/auth` and `google.golang.org/api` idtoken validators:** nothing in the call graph reaches them.
- **`cloud.google.com/go/auth/internal/jwt` `VerifyJWS`:** no callers.
- **`golang.org/x/oauth2/jws`:** only the Google service-account flow uses it. The app doesn't use that flow. Anthropic Vertex is the only code that would, and the app never calls it.
- **`enterprise-certificate-proxy` pkcs11 signer:** it runs outside the app's call path.
- **`golang.org/x/crypto`:** `curve25519`, `nacl/sign`, `nacl/box` and `otr` have no non-test importers.

I did not report `golang.org/x/crypto/ssh`, `acme`, `ocsp` or `pkcs12`, or the `ed25519` wrapper. I only skimmed them for non-test importers and listed none.

```json
{"claims": [
{"component":"github.com/lib/pq","file":"conn.go","lines":[1482,1482],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql","file":"auth.go","lines":[169,169],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql","file":"auth.go","lines":[227,228],"algorithm":"RSA","what":"public-key-encryption","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql","file":"auth.go","lines":[237,265],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"github.com/lithammer/shortuuid/v4","file":"shortuuid.go","lines":[72,72],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa.go","lines":[65,65],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa.go","lines":[88,88],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa_pss.go","lines":[103,103],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa_pss.go","lines":[127,127],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ecdsa.go","lines":[83,83],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ecdsa.go","lines":[111,111],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ed25519.go","lines":[49,49],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ed25519.go","lines":[73,73],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/credentials","file":"ssocreds/sso_cached_token.go","lines":[32,32],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/credentials","file":"logincreds/dpop.go","lines":[65,65],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/service/internal/checksum","file":"algorithms.go","lines":[98,98],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/internal/v4a","file":"v4a.go","lines":[60,60],"algorithm":"ECDSA","what":"key","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/internal/v4a","file":"v4a.go","lines":[146,149],"algorithm":"ECDSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/internal/v4a","file":"internal/crypto/ecc.go","lines":[70,70],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2/service/internal/checksum","file":"algorithms.go","lines":[165,165],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/aws/smithy-go","file":"transport/http/md5_checksum.go","lines":[13,13],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/uuid","file":"hash.go","lines":[50,50],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/uuid","file":"hash.go","lines":[58,58],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/gorilla/websocket","file":"util.go","lines":[20,20],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/coder/websocket","file":"accept.go","lines":[373,373],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/net","file":"websocket/hybi.go","lines":[391,391],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth","file":"credentials/idtoken/validate.go","lines":[207,207],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth","file":"credentials/idtoken/validate.go","lines":[242,242],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth","file":"internal/jwt/jwt.go","lines":[195,195],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth","file":"internal/jwt/jwt.go","lines":[202,202],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"google.golang.org/api","file":"idtoken/validate.go","lines":[206,206],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"google.golang.org/api","file":"idtoken/validate.go","lines":[234,234],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/oauth2","file":"jws/jws.go","lines":[160,160],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/oauth2","file":"jws/jws.go","lines":[179,179],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/googleapis/enterprise-certificate-proxy","file":"internal/signer/linux/pkcs11/pkcs11.go","lines":[241,241],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"github.com/googleapis/enterprise-certificate-proxy","file":"internal/signer/linux/pkcs11/pkcs11.go","lines":[254,254],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"curve25519/curve25519.go","lines":[39,39],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"curve25519/curve25519.go","lines":[78,78],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"nacl/sign/sign.go","lines":[31,31],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"nacl/sign/sign.go","lines":[44,44],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"nacl/sign/sign.go","lines":[61,61],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"nacl/box/box.go","lines":[71,71],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"nacl/box/box.go","lines":[82,82],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"otr/otr.go","lines":[1086,1086],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"otr/otr.go","lines":[1221,1221],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"otr/otr.go","lines":[1232,1232],"algorithm":"DSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"otr/otr.go","lines":[1242,1242],"algorithm":"DSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"otr/otr.go","lines":[1275,1278],"algorithm":"DSA","what":"key-generation","verdict":"unreachable"}
]}
```