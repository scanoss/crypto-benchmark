I couldn't run a Go call-graph tool here, so the reachable/unreachable verdicts come from reading source and import graphs. The scanner inventory only covered npm packages, so I found the Go uses with grep.

**Reachable from `app/cmd/memos`**
- `lib/pq` `conn.go:1482` uses MD5 for Postgres password auth. The `store/db/postgres` package is linked into the binary.
- `go-sql-driver/mysql` `auth.go:169` uses SHA-1 for native-password auth. `auth.go:227-228` does RSA-OAEP encryption with SHA-1 for the sha256/caching-sha2 password path.
- `lithammer/shortuuid` `shortuuid.go:72` uses SHA-1. `NewWithNamespace` is called from `server/api/user_service_memo_import.go:78`.
- `aws-sdk-go-v2/credentials` `ssocreds/sso_cached_token.go:32` uses SHA-1. It is linked in through `config`.
- `aws-sdk-go-v2/credentials` `logincreds/dpop.go:65` does an ECDSA sign. It is also linked in through `config`.
- `aws-sdk-go-v2/service/internal/checksum` `algorithms.go:98` uses SHA-1 and `algorithms.go:165` uses MD5. Both sit on the S3 checksum path.
- `aws-sdk-go-v2/internal/v4a` `v4a.go:146` builds a P-256 ECDSA key and `v4a.go:480` signs with it. The S3 client imports it.
- `golang-jwt/jwt/v5` is a judgement call. The app only signs and accepts HS256, but the RSA, RSA-PSS, ECDSA and Ed25519 methods are registered in `init`. `Parse` and `SignedString` reach them by interface dispatch, so a static call graph would count them as reachable. At runtime the app's key function rejects any non-HS256 token before `Verify` runs.
- `golang.org/x/oauth2` `jws/jws.go:160` does an RSA sign. It is reached through `google/jwt.go:97`.

**Never called**
- `jwt/v5` key-parsing helpers: `ecdsa_utils.go`, `ed25519_utils.go`, `rsa_utils.go`.
- `golang.org/x/oauth2` `jws/jws.go:179` (RSA verify).
- `aws-sdk-go-v2/internal/v4a` `internal/crypto/ecc.go:70` (ECDSA verify).
- `smithy-go` `transport/http/md5_checksum.go:13` (MD5). S3 doesn't use `AddContentChecksumMiddleware`.
- `google/uuid` `hash.go:50` (MD5) and `hash.go:58` (SHA-1). The app and shortuuid only call the random UUID constructors.
- `gorilla/websocket` `util.go:20`, `coder/websocket` `accept.go:373`, `x/net/websocket` `hybi.go:391`. The websocket accept-key SHA-1 is server-side only, and the app and its libraries only dial.
- `x/net/xsrftoken` `xsrf.go:47` (HMAC-SHA-1). Nothing imports it.
- `x/crypto` `ssh/keys.go` (RSA, ECDSA, Ed25519 verify and MD5 fingerprint at 1725), `ssh/kex.go` (ECDH, X25519), `ssh/mac.go:79`, `curve25519/curve25519.go`, `ed25519/ed25519.go`, `nacl/sign/sign.go`, `otr/otr.go` (DSA and SHA-1), `pkcs12/mac.go:45` and `acme/autocert/autocert.go:636-638`. Nothing reachable imports these.
- `cloud.google.com/go/auth` `credentials/idtoken/validate.go` (RSA and ECDSA verify at 207 and 242) and `internal/jwt/jwt.go:195,202`. Nothing reachable imports them.
- The `google.golang.org/api` `idtoken` package is not in the claims (it has the same RSA/ECDSA verify code at `validate.go:206,234`).
- `modernc.org/libc` has translated C code with MD5 and bcrypt helpers. I did not treat it as Go calls.
- I left out generic TLS and X.509 parsing calls, since they don't fix one of the algorithms you asked about.

```json
{"claims": [
{"component":"github.com/lib/pq@v1.12.3","file":"conn.go","lines":[1482,1482],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql@v1.10.2","file":"auth.go","lines":[169,169],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql@v1.10.2","file":"auth.go","lines":[227,228],"algorithm":"RSA","what":"public-key-encryption","verdict":"reachable"},
{"component":"github.com/lithammer/shortuuid/v4@v4.3.0","file":"shortuuid.go","lines":[72,72],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/credentials@v1.21.4","file":"ssocreds/sso_cached_token.go","lines":[32,32],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/credentials@v1.21.4","file":"logincreds/dpop.go","lines":[65,65],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/service/internal/checksum@v1.11.14","file":"algorithms.go","lines":[98,98],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/service/internal/checksum@v1.11.14","file":"algorithms.go","lines":[165,165],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/internal/v4a@v1.5.13","file":"v4a.go","lines":[146,148],"algorithm":"ECDSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/internal/v4a@v1.5.13","file":"v4a.go","lines":[480,480],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/internal/v4a@v1.5.13","file":"internal/crypto/ecc.go","lines":[70,70],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/aws/smithy-go@v1.28.10","file":"transport/http/md5_checksum.go","lines":[13,13],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.3.1","file":"rsa.go","lines":[65,65],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.3.1","file":"rsa.go","lines":[88,88],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.3.1","file":"rsa_pss.go","lines":[103,103],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.3.1","file":"rsa_pss.go","lines":[127,127],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.3.1","file":"ecdsa.go","lines":[83,83],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.3.1","file":"ecdsa.go","lines":[111,111],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.3.1","file":"ed25519.go","lines":[49,49],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.3.1","file":"rsa_utils.go","lines":[27,28],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.3.1","file":"ecdsa_utils.go","lines":[27,28],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.3.1","file":"ed25519_utils.go","lines":[28,28],"algorithm":"Ed25519","what":"key","verdict":"unreachable"},
{"component":"golang.org/x/oauth2@v0.38.0","file":"jws/jws.go","lines":[160,160],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"golang.org/x/oauth2@v0.38.0","file":"jws/jws.go","lines":[179,179],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth@v0.23.1","file":"credentials/idtoken/validate.go","lines":[207,207],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth@v0.23.1","file":"credentials/idtoken/validate.go","lines":[242,242],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth@v0.23.1","file":"internal/jwt/jwt.go","lines":[195,195],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth@v0.23.1","file":"internal/jwt/jwt.go","lines":[202,202],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/google/uuid@v1.6.0","file":"hash.go","lines":[50,50],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/uuid@v1.6.0","file":"hash.go","lines":[58,58],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/gorilla/websocket@v1.5.3","file":"util.go","lines":[20,20],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/coder/websocket@v1.8.15","file":"accept.go","lines":[373,373],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/net@v0.63.0","file":"websocket/hybi.go","lines":[391,391],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/net@v0.63.0","file":"xsrftoken/xsrf.go","lines":[47,47],"algorithm":"SHA-1","what":"mac","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"ssh/keys.go","lines":[601,601],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"ssh/keys.go","lines":[764,764],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"ssh/keys.go","lines":[1022,1022],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"ssh/keys.go","lines":[1725,1725],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"ssh/kex.go","lines":[226,226],"algorithm":"ECDH","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"ssh/kex.go","lines":[474,474],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"ssh/mac.go","lines":[79,82],"algorithm":"SHA-1","what":"mac","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"ssh/knownhosts/knownhosts.go","lines":[543,543],"algorithm":"SHA-1","what":"mac","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"curve25519/curve25519.go","lines":[39,39],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"ed25519/ed25519.go","lines":[65,65],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"nacl/sign/sign.go","lines":[44,44],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"otr/otr.go","lines":[1232,1232],"algorithm":"DSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"otr/otr.go","lines":[1242,1242],"algorithm":"DSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"otr/otr.go","lines":[1275,1278],"algorithm":"DSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"pkcs12/mac.go","lines":[45,45],"algorithm":"SHA-1","what":"mac","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"acme/autocert/autocert.go","lines":[636,638],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"}
]}
```