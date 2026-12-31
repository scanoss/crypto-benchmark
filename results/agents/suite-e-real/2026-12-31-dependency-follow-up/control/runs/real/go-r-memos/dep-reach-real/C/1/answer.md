Nothing in the application's entry path reaches RSA, DSA, ECDSA, ECDH, Ed25519 or X25519 through a dependency. It does reach SHA-1 and MD5, and it reaches ECDSA signing inside the AWS SDK. The inventory tool only covered npm packages, so I found these by grepping the Go sources under `deps/`. I built the package import closure from `app/cmd/memos` with a script, because there is no `go` toolchain here. Then I checked call paths by hand.

I did not scan every file under `deps/`, so the unreachable list may not be exhaustive. Files that no package in the closure imports (for example `golang.org/x/crypto/ssh`, `otr`, `nacl`, `acme` and `x/net/websocket`) are unreachable, and I listed only the main uses in them.

**Reachable**
- **`lib/pq`, MD5:** `conn.go:1482` (`md5s`) is called at line 1308 for Postgres MD5 password authentication.
- **`go-sql-driver/mysql`, SHA-1 and RSA:**
  - `auth.go:169` is the SHA-1 password scramble.
  - `auth.go:227-228` is RSA-OAEP password encryption with a SHA-1 hash, used by the caching_sha2 login.
  - The app calls `mysql.ParseDSN` and opens the MySQL driver.
- **`lithammer/shortuuid`, SHA-1:** `shortuuid.go:72` (`hashedUUID`) is reached because the app calls `shortuuid.NewWithNamespace` in `user_service_memo_import.go:78`.
- **AWS SDK, SHA-1:**
  - `ssocreds/sso_cached_token.go:32` is reached via `config.LoadDefaultConfig`, which the S3 driver calls.
  - `checksum/algorithms.go:98` is the S3 checksum hash.
- **AWS SDK, ECDSA:**
  - `logincreds/dpop.go:65` is reached through the config credential resolution.
  - `v4a/v4a.go:480` is the SigV4a signer, wired into the S3 client's signer wrapper.
- **Judgement call on these AWS entries:** I counted them reachable on static call paths. At run time they only fire for SSO, login-session or SigV4a configurations.

**Unreachable**
- **`golang-jwt/jwt/v5`:** the app only signs and parses HS256. Its key function rejects any other algorithm before `Verify` runs, and the parse call sets no valid-methods list.
  - RSA PKCS1v15: `rsa.go:65` and `rsa.go:88`.
  - RSA-PSS: `rsa_pss.go:103` and `rsa_pss.go:127`.
  - ECDSA: `ecdsa.go:83` and `ecdsa.go:111`.
  - Ed25519: `ed25519.go:49`.
- **`google/uuid`:** `NewMD5` and `NewSHA1` (`hash.go:50`, `hash.go:58`) have no callers.
- **AWS and smithy-go, MD5:** `checksum/algorithms.go:165` and smithy-go `md5_checksum.go:13` have no callers.
- **AWS v4a, ECDSA:** `ecc.go:70` (`VerifySignature`) has no callers.
- **Websocket libraries, SHA-1:** `coder/websocket` `accept.go:373` and `gorilla/websocket` `util.go:20` are only reached from OpenAI realtime and genai live code, which the app doesn't call.
- **`cloud.google.com/go/auth`:** `internal/jwt/jwt.go` lines 195 (RSA) and 202 (ECDSA) belong to `VerifyJWS`, which has no callers.
- **`golang.org/x/oauth2`:** `internal/oauth2.go` lines 25-27 (RSA key parse) are called only from the `jwt` and `google` packages, which are not in the closure.
- **`golang.org/x/oauth2/jws`:** lines 160 (RSA sign) and 179 (RSA verify) are in a package the app never imports.
- **`enterprise-certificate-proxy`, `pkcs11.go`:** line 241 (RSA-OAEP) and line 254 (SHA-1) are in the Linux signer, which isn't in the closure.
- **`x/net`:** `websocket/hybi.go:391` and `xsrftoken/xsrf.go:47` (SHA-1) are in packages the app doesn't import.
- **`x/crypto` packages that are not imported:**
  - `ssh/keys.go`: Ed25519 verify (668), ECDSA verify (764) and MD5 fingerprint (1725).
  - `ssh/kex.go:226`: ECDSA key generation.
  - `otr/otr.go`: DSA sign (1242) and verify (1232).
  - `nacl/box/box.go`: X25519 (71, 82).
  - `pkcs12/pbkdf.go:19`: SHA-1.
  - `acme/autocert/autocert.go`: RSA key generation (636).
  - `acme/acme.go:787`: ECDSA key generation.

```json
{"claims": [
{"component":"github.com/lib/pq","file":"conn.go","lines":[1481,1485],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql","file":"auth.go","lines":[169,172],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql","file":"auth.go","lines":[227,228],"algorithm":"RSA","what":"public-key-encryption","verdict":"reachable"},
{"component":"github.com/lithammer/shortuuid/v4","file":"shortuuid.go","lines":[72,75],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/credentials","file":"ssocreds/sso_cached_token.go","lines":[32,35],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/service/internal/checksum","file":"algorithms.go","lines":[98,98],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/credentials","file":"logincreds/dpop.go","lines":[65,65],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/internal/v4a","file":"v4a.go","lines":[480,480],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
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
{"component":"github.com/coder/websocket","file":"accept.go","lines":[373,373],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/gorilla/websocket","file":"util.go","lines":[20,20],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth","file":"internal/jwt/jwt.go","lines":[195,195],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth","file":"internal/jwt/jwt.go","lines":[202,202],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth","file":"credentials/idtoken/validate.go","lines":[207,207],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth","file":"credentials/idtoken/validate.go","lines":[242,242],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/oauth2","file":"internal/oauth2.go","lines":[25,27],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"golang.org/x/oauth2","file":"jws/jws.go","lines":[160,160],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/oauth2","file":"jws/jws.go","lines":[179,179],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/googleapis/enterprise-certificate-proxy","file":"internal/signer/linux/pkcs11/pkcs11.go","lines":[241,241],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"github.com/googleapis/enterprise-certificate-proxy","file":"internal/signer/linux/pkcs11/pkcs11.go","lines":[254,254],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/net","file":"websocket/hybi.go","lines":[391,391],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/net","file":"xsrftoken/xsrf.go","lines":[47,47],"algorithm":"SHA-1","what":"mac","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[668,668],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[764,764],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[1725,1725],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/kex.go","lines":[226,226],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"otr/otr.go","lines":[1242,1242],"algorithm":"DSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"otr/otr.go","lines":[1232,1232],"algorithm":"DSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"nacl/box/box.go","lines":[71,71],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"nacl/box/box.go","lines":[82,82],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"pkcs12/pbkdf.go","lines":[19,19],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"acme/autocert/autocert.go","lines":[636,636],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"acme/acme.go","lines":[787,787],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"}
]}
```