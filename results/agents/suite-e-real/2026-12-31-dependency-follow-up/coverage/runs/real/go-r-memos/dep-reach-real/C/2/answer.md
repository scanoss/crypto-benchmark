I traced reachability by hand, because the Go inventory returned no data and there is no `go` toolchain here. I searched the dependency source for RSA, DSA, ECDSA, Ed25519, X25519, MD5 and SHA-1 calls, then followed imports and call sites from `app/cmd/memos` into each match. I did not build a call graph, so the verdicts below are judgements. I covered every match in the dependency tree except `x/crypto` (`ssh`, `otr`, `acme`, `curve25519`, `pkcs12`). For those I only confirmed that the app imports `bcrypt` and nothing that reaches them.

**Reachable**
- **`lib/pq` (PostgreSQL driver):** `conn.go:1482` computes MD5 for password authentication. `store/db/postgres` opens the driver.
- **`go-sql-driver/mysql` (MySQL driver):** `auth.go:169` uses SHA-1 in `scramblePassword`. `auth.go:227-228` does RSA-OAEP with SHA-1 in `encryptPassword`. `store/db/mysql` opens the driver.
- **`shortuuid`:** `shortuuid.go:72` uses SHA-1 to derive UUIDv5 values. `importedUID` in `server/api/user_service_memo_import.go` calls it.
- **AWS S3 checksum code:** `checksum@v1.11.14/algorithms.go:98` is the SHA-1 constructor. It sits in a switch that `NewAlgorithmHash` runs on the `PutObject` path. The app only calls `PutObject`, and it sets request checksums to "when required", so SHA-1 may not actually run. I count it as reachable because the call path exists.
- **AWS credential loading:** `config.LoadDefaultConfig` links these two, but the app supplies static credentials, so at runtime they probably never run. I count them as reachable on the static path.
  - SHA-1 in `ssocreds/sso_cached_token.go:32`.
  - ECDSA signing in `logincreds/dpop.go:65`.

**Unreachable**
- **`golang-jwt/jwt/v5`:** the app only signs with HS256. Its key function rejects any other algorithm before verification. These RSA, ECDSA and Ed25519 methods are linked in but never run:
  - `rsa.go:65`, `rsa.go:88`
  - `rsa_pss.go:103`, `rsa_pss.go:127`
  - `ecdsa.go:83`, `ecdsa.go:111`
  - `ed25519.go:49`

  A call graph that treats interface calls as possible would flag these as reachable.
- **`google/uuid`:** only `NewV4` is used. The MD5 and SHA-1 constructors at `hash.go:50` and `hash.go:58` are never called.
- **AWS:** `computeMD5Checksum` has no caller in `aws-sdk-go-v2/service/internal/checksum` (`algorithms.go:165`). In `smithy-go`, `md5_checksum.go:13` is only used by a content-checksum middleware that the app's `PutObject` call does not use. The v4a `ecdsa.Verify` (`ecc.go:70`) has no caller, and `awstesting/certificate_utils.go:82` and `:133` are test helpers.
- **Google auth and `oauth2`:**
  - `cloud.google.com/go/auth` `credentials/idtoken/validate.go:207`, `:242`.
  - `cloud.google.com/go/auth` `internal/jwt/jwt.go:195`, `:202`.
  - `google.golang.org/api` `idtoken/validate.go:206`, `:234`.
  - `oauth2` `jws/jws.go:160`, `:179`.

  Only token verification and some signing sit behind these, and I saw no path from the app to them.
- **WebSocket libraries:** the app never calls the genai Live API. Server-side handshake SHA-1 is also unused.
  - `coder/websocket` `accept.go:373`.
  - `gorilla/websocket` `util.go:20`.
  - `x/net` `websocket/hybi.go:391`.
- **`enterprise-certificate-proxy`:** `pkcs11.go:241`, `:254`. This is a separate signer binary.
- **`x/crypto`:** the app only uses `bcrypt`.
  - `ssh/keys.go:601`, `:668`, `:764`, `:911`, `:1022`, `:1725`
  - `ssh/kex.go:226`, `:337`
  - `curve25519/curve25519.go:39`, `:78`
  - `otr/otr.go:1232`, `:1242`, `:1275`, `:1278`
  - `acme/autocert/autocert.go:636`, `:638`
  - `pkcs12/pbkdf.go:19`

```json
{"claims": [
{"component":"github.com/lib/pq","file":"conn.go","lines":[1482,1482],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql","file":"auth.go","lines":[169,169],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql","file":"auth.go","lines":[227,228],"algorithm":"RSA","what":"public-key-encryption","verdict":"reachable"},
{"component":"github.com/lithammer/shortuuid/v4","file":"shortuuid.go","lines":[72,72],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/service/internal/checksum","file":"algorithms.go","lines":[98,98],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/credentials","file":"ssocreds/sso_cached_token.go","lines":[32,32],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/credentials","file":"logincreds/dpop.go","lines":[65,65],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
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
{"component":"github.com/aws/aws-sdk-go-v2/internal/v4a","file":"internal/crypto/ecc.go","lines":[70,70],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2","file":"internal/awstesting/certificate_utils.go","lines":[82,82],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2","file":"internal/awstesting/certificate_utils.go","lines":[133,133],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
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
{"component":"github.com/googleapis/enterprise-certificate-proxy","file":"internal/signer/linux/pkcs11/pkcs11.go","lines":[241,241],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"github.com/googleapis/enterprise-certificate-proxy","file":"internal/signer/linux/pkcs11/pkcs11.go","lines":[254,254],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[601,601],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[668,668],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[764,764],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[911,911],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[1022,1022],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[1725,1725],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/kex.go","lines":[226,226],"algorithm":"ECDH","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/kex.go","lines":[337,337],"algorithm":"ECDH","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"curve25519/curve25519.go","lines":[39,39],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"curve25519/curve25519.go","lines":[78,78],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"otr/otr.go","lines":[1232,1232],"algorithm":"DSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"otr/otr.go","lines":[1242,1242],"algorithm":"DSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"otr/otr.go","lines":[1275,1278],"algorithm":"DSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"acme/autocert/autocert.go","lines":[636,636],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"acme/autocert/autocert.go","lines":[638,638],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"pkcs12/pbkdf.go","lines":[19,19],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"}
]}
```