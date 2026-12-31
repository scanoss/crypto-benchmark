Most of the SHA-1, MD5, RSA and EC uses in the dependencies are not reachable. The reachable ones are in the MySQL and Postgres drivers, `shortuuid`, the AWS SDK and the Google auth library. I had no Go toolchain, so I did not build a call graph. I judged reachability by reading the source: the application imports the dependency, and I looked for a caller on a path from `app/cmd/memos`. That path runs through `server`, `store/db` and the cloud clients.

**Reachable**
- **MySQL driver** (`go-sql-driver/mysql`): the MySQL auth handshake uses SHA-1 and RSA-OAEP. It also parses the server's RSA public key. This is reached through `store/db/mysql`.
- **Postgres driver** (`lib/pq`): `conn.go:1482` computes MD5 for Postgres password auth.
- **`shortuuid`**: `NewWithNamespace` hashes with SHA-1. The application calls it in `user_service_memo_import.go`.
- **AWS SDK**:
  - `ssocreds` uses SHA-1 for the cache filename, reached from `config`.
  - The S3 checksum middleware calls `NewAlgorithmHash`, which can return a SHA-1 hasher.
  - `logincreds` DPoP signs with ECDSA and parses an EC key.
  - The S3 client wires in SigV4a, which derives a P-256 key and signs with it.
- **Google auth** (`cloud.google.com/go/auth`): `ParseKey` parses PKCS1 (RSA) and EC private keys. `genai.NewClient` can reach it through `credentials.DetectDefault`. The application only uses the Gemini API backend, so this is reachable on the code path but may not run in practice.

**Unreachable**
- **`golang-jwt/jwt`**: the application only uses HS256, so the RSA, RSA-PSS, ECDSA and Ed25519 sign, verify and key-parse code is never called.
- **`google/uuid`**: nothing calls `NewMD5` or `NewSHA1`.
- **AWS and `smithy-go`**: `computeMD5Checksum` has no caller in either, and `AddContentChecksumMiddleware` is never called. The `ecc.go` ECDSA verify in `v4a` also has no non-test caller.
- **Google `idtoken` validation**, the `auth/internal/jwt` verify, and `oauth2/jws` and its key parser: no reachable importer calls them.
- **Websocket libraries**: `gorilla`, `coder` and `x/net` use SHA-1 for the handshake. Only `genai` Live and the OpenAI realtime client import them, and the application uses neither.
- **`x/net/xsrftoken`**: it is not imported.
- **`x/crypto`**: the application only uses `bcrypt`. The `ssh`, `ssh/agent`, `acme`, `autocert`, `ocsp`, `pkcs12`, `otr`, `nacl`, `ed25519` and `x509roots` packages are not imported by anything reachable.

I left out generic `x509.ParseCertificate` calls, because they don't fix one of your algorithms. I also left out the `enterprise-certificate-proxy` and `s2a-go` calls: their key type is unknown and I couldn't tell whether they are reachable. For `x/crypto`, I listed only the main calls in the packages named above, not every SSH key type or lookup table. The `mysql/auth.go` line 169 claim is SHA-1 for the native-password scramble.

```json
{"claims": [
{"component":"github.com/go-sql-driver/mysql@v1.10.2","file":"auth.go","lines":[169,169],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql@v1.10.2","file":"auth.go","lines":[227,227],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql@v1.10.2","file":"auth.go","lines":[228,228],"algorithm":"RSA","what":"public-key-encryption","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql@v1.10.2","file":"auth.go","lines":[434,434],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql@v1.10.2","file":"auth.go","lines":[466,466],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"github.com/lib/pq@v1.12.3","file":"conn.go","lines":[1482,1482],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"github.com/lithammer/shortuuid/v4@v4.3.0","file":"shortuuid.go","lines":[72,72],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/credentials@v1.21.4","file":"ssocreds/sso_cached_token.go","lines":[32,32],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/service/internal/checksum@v1.11.14","file":"algorithms.go","lines":[98,98],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/credentials@v1.21.4","file":"logincreds/dpop.go","lines":[65,65],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/credentials@v1.21.4","file":"logincreds/dpop.go","lines":[83,83],"algorithm":"ECDSA","what":"key","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/internal/v4a@v1.5.13","file":"v4a.go","lines":[146,148],"algorithm":"ECDSA","what":"key","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/internal/v4a@v1.5.13","file":"v4a.go","lines":[480,480],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"cloud.google.com/go/auth@v0.23.1","file":"internal/internal.go","lines":[91,91],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"cloud.google.com/go/auth@v0.23.1","file":"internal/internal.go","lines":[92,92],"algorithm":"ECDSA","what":"key","verdict":"reachable"},

{"component":"github.com/golang-jwt/jwt/v5@v5.3.1","file":"rsa.go","lines":[65,65],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.3.1","file":"rsa.go","lines":[88,88],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.3.1","file":"rsa_pss.go","lines":[103,103],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.3.1","file":"rsa_pss.go","lines":[127,127],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.3.1","file":"ecdsa.go","lines":[83,83],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.3.1","file":"ecdsa.go","lines":[111,111],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.3.1","file":"ed25519.go","lines":[49,49],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.3.1","file":"ed25519.go","lines":[73,73],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.3.1","file":"ecdsa_utils.go","lines":[27,27],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.3.1","file":"ecdsa_utils.go","lines":[54,54],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.3.1","file":"ed25519_utils.go","lines":[28,28],"algorithm":"Ed25519","what":"key","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.3.1","file":"ed25519_utils.go","lines":[53,53],"algorithm":"Ed25519","what":"key","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.3.1","file":"rsa_utils.go","lines":[27,27],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.3.1","file":"rsa_utils.go","lines":[63,63],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.3.1","file":"rsa_utils.go","lines":[90,90],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"github.com/google/uuid@v1.6.0","file":"hash.go","lines":[50,50],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/uuid@v1.6.0","file":"hash.go","lines":[58,58],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2/service/internal/checksum@v1.11.14","file":"algorithms.go","lines":[165,165],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/aws/smithy-go@v1.28.10","file":"transport/http/md5_checksum.go","lines":[13,13],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2/internal/v4a@v1.5.13","file":"internal/crypto/ecc.go","lines":[70,70],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth@v0.23.1","file":"internal/jwt/jwt.go","lines":[195,195],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth@v0.23.1","file":"internal/jwt/jwt.go","lines":[202,202],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth@v0.23.1","file":"credentials/idtoken/validate.go","lines":[207,207],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth@v0.23.1","file":"credentials/idtoken/validate.go","lines":[242,242],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"google.golang.org/api@v0.293.0","file":"idtoken/validate.go","lines":[206,206],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"google.golang.org/api@v0.293.0","file":"idtoken/validate.go","lines":[234,234],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/oauth2@v0.38.0","file":"jws/jws.go","lines":[160,160],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/oauth2@v0.38.0","file":"jws/jws.go","lines":[179,179],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/oauth2@v0.38.0","file":"internal/oauth2.go","lines":[25,27],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"github.com/gorilla/websocket@v1.5.3","file":"util.go","lines":[20,20],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/coder/websocket@v1.8.15","file":"accept.go","lines":[373,373],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/net@v0.63.0","file":"websocket/hybi.go","lines":[391,391],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/net@v0.63.0","file":"xsrftoken/xsrf.go","lines":[47,47],"algorithm":"SHA-1","what":"mac","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"ssh/keys.go","lines":[668,668],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"ssh/keys.go","lines":[764,764],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"ssh/keys.go","lines":[911,911],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"ssh/keys.go","lines":[1022,1022],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"ssh/keys.go","lines":[1725,1725],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"ssh/kex.go","lines":[226,226],"algorithm":"ECDH","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"ssh/kex.go","lines":[337,337],"algorithm":"ECDH","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"ed25519/ed25519.go","lines":[51,51],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"ed25519/ed25519.go","lines":[65,65],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"ed25519/ed25519.go","lines":[71,71],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"nacl/sign/sign.go","lines":[31,31],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"nacl/box/box.go","lines":[71,71],"algorithm":"X25519","what":"key","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"nacl/box/box.go","lines":[82,82],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"otr/otr.go","lines":[1232,1232],"algorithm":"DSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"otr/otr.go","lines":[1242,1242],"algorithm":"DSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"otr/otr.go","lines":[1278,1278],"algorithm":"DSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"otr/otr.go","lines":[1086,1086],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"pkcs12/pbkdf.go","lines":[19,19],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"x509roots/nss/parser.go","lines":[99,99],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"acme/autocert/autocert.go","lines":[636,636],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"acme/autocert/autocert.go","lines":[638,638],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"acme/acme.go","lines":[787,787],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"}
]}
```