I traced this by reading source. The inventory tool only lists npm packages, and no Go toolchain was available. Reachability is my own static judgement from import and call chains, not a computed call graph. I did not check anything outside the selected files, so the list is not exhaustive.

I did not report plain X.509 certificate parsing, TLS root-pool setup, or the Go test and example files. I also left out the `s2a-go` and `enterprise-certificate-proxy` code, so those are not covered.

**Reachable from `app/cmd/memos`**
- **jwt v5 (`golang-jwt/jwt/v5`):** the app signs and verifies HS256 tokens only. The RSA, RSA-PSS, ECDSA and Ed25519 `Sign` and `Verify` methods are still reached through the `SigningMethod` interface, which is registered at init, so I counted them as reachable. This is the least certain group, because the app's key function rejects non-HS256 tokens at runtime.
- **`lib/pq`:** MD5 password authentication in `conn.go`. `store/db` imports the postgres driver.
- **`go-sql-driver/mysql`:** SHA-1 password scrambling (`auth.go` line 169) and RSA-OAEP password encryption with SHA-1 (`auth.go` line 228). Server public keys are parsed at lines 434 and 466.
- **`shortuuid`:** SHA-1 in `hashedUUID`. The app calls `shortuuid.NewWithNamespace` in `user_service_memo_import.go`.
- **AWS SDK and smithy:** the S3 storage provider calls `config.LoadDefaultConfig` and builds an S3 client. That reaches:
  - SigV4a ECDSA key derivation and signing.
  - The ECDSA DPoP signature in `logincreds`.
  - SHA-1 in `ssocreds` and the checksum package.
  - MD5 in the checksum package and in smithy.
- **`cloud.google.com/go/auth`:** `ParseKey` accepts RSA and EC private keys. This is reachable via `genai`, but I did not confirm the call path in detail.

**Not reached**
- **`google/uuid` `NewMD5` and `NewSHA1`:** nothing calls them.
- **Websocket libraries:** `coder/websocket`, `gorilla/websocket` and `x/net/websocket` compute the SHA-1 accept key only on the server side. The app does not use their server or live paths.
- **`x/net/xsrftoken`:** its HMAC-SHA-1 is never called.
- **`x/crypto/ssh`:** no dependency imports it.
- **`x/oauth2/jws`:** the app imports only the root `oauth2` package.
- **Verification-only code:** `VerifySignature` in `v4a/ecc.go` and `VerifyJWS` in `cloud.google.com/go/auth/internal/jwt` have no caller from the app.
- **`jwt/v5` PEM key parsers (`*_utils.go`):** the app never calls them.

```json
{"claims": [
{"component":"github.com/golang-jwt/jwt/v5@v5.3.1","file":"rsa.go","lines":[65,65],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.3.1","file":"rsa.go","lines":[88,88],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.3.1","file":"rsa_pss.go","lines":[103,103],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.3.1","file":"rsa_pss.go","lines":[127,127],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.3.1","file":"ecdsa.go","lines":[83,83],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.3.1","file":"ecdsa.go","lines":[111,111],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.3.1","file":"ed25519.go","lines":[49,49],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.3.1","file":"ed25519.go","lines":[73,73],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.3.1","file":"rsa_utils.go","lines":[27,28],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.3.1","file":"ecdsa_utils.go","lines":[27,28],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.3.1","file":"ed25519_utils.go","lines":[28,28],"algorithm":"Ed25519","what":"key","verdict":"unreachable"},
{"component":"github.com/lib/pq@v1.12.3","file":"conn.go","lines":[1481,1485],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql@v1.10.2","file":"auth.go","lines":[169,169],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql@v1.10.2","file":"auth.go","lines":[227,228],"algorithm":"RSA","what":"public-key-encryption","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql@v1.10.2","file":"auth.go","lines":[227,227],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/lithammer/shortuuid/v4@v4.3.0","file":"shortuuid.go","lines":[72,75],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/google/uuid@v1.6.0","file":"hash.go","lines":[50,50],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/uuid@v1.6.0","file":"hash.go","lines":[58,58],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2/internal/v4a@v1.5.13","file":"v4a.go","lines":[107,150],"algorithm":"ECDSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/internal/v4a@v1.5.13","file":"v4a.go","lines":[480,480],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/internal/v4a@v1.5.13","file":"internal/crypto/ecc.go","lines":[70,70],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2/credentials@v1.21.4","file":"logincreds/dpop.go","lines":[65,65],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/credentials@v1.21.4","file":"ssocreds/sso_cached_token.go","lines":[32,37],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/service/internal/checksum@v1.11.14","file":"algorithms.go","lines":[98,98],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/service/internal/checksum@v1.11.14","file":"algorithms.go","lines":[165,165],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"github.com/aws/smithy-go@v1.28.10","file":"transport/http/md5_checksum.go","lines":[13,13],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"cloud.google.com/go/auth@v0.23.1","file":"internal/internal.go","lines":[90,92],"algorithm":"unknown","what":"key","verdict":"reachable"},
{"component":"cloud.google.com/go/auth@v0.23.1","file":"internal/jwt/jwt.go","lines":[195,195],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth@v0.23.1","file":"internal/jwt/jwt.go","lines":[202,202],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/oauth2@v0.38.0","file":"jws/jws.go","lines":[160,160],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/oauth2@v0.38.0","file":"jws/jws.go","lines":[179,179],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/coder/websocket@v1.8.15","file":"accept.go","lines":[373,373],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/gorilla/websocket@v1.5.3","file":"util.go","lines":[20,20],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/net@v0.63.0","file":"websocket/hybi.go","lines":[391,391],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/net@v0.63.0","file":"xsrftoken/xsrf.go","lines":[47,47],"algorithm":"SHA-1","what":"mac","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"ssh/keys.go","lines":[601,601],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"ssh/keys.go","lines":[668,668],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"ssh/keys.go","lines":[764,764],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"ssh/keys.go","lines":[911,911],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"ssh/keys.go","lines":[1022,1022],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"ssh/keys.go","lines":[1725,1725],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"ssh/kex.go","lines":[226,226],"algorithm":"ECDH","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"ssh/kex.go","lines":[337,337],"algorithm":"ECDH","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"ssh/mac.go","lines":[79,82],"algorithm":"SHA-1","what":"mac","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"ssh/knownhosts/knownhosts.go","lines":[543,543],"algorithm":"SHA-1","what":"mac","verdict":"unreachable"},
{"component":"pkg:npm/react-dom@19.3.1","file":"cjs/react-dom-server.node.development.js","lines":[4262,4262],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:npm/uuid@14.0.3","file":"dist-node/md5.js","lines":[9,9],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:npm/uuid@14.0.3","file":"dist-node/sha1.js","lines":[9,9],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"}
]}
```