Of the uses I found in the dependencies, 7 are reachable from `app/cmd/memos` and the rest are not. I traced reachability by reading source: there is no Go toolchain here, and the scanner inventory only covers npm packages. The call paths are my own tracing, not a computed call graph.

**Reachable**
- **`lib/pq` conn.go:1482:** `md5s` computes MD5 for PostgreSQL password authentication (conn.go:1308). It is reachable because the app's `store/db/postgres` package imports the driver.
- **`go-sql-driver/mysql` auth.go:169, 227–228:** SHA-1 for the native password scramble, and RSA-OAEP with SHA-1 for `caching_sha2` password encryption. The app's `store/db/mysql` package imports this driver.
- **`shortuuid` shortuuid.go:72:** SHA-1 in `hashedUUID`, which `NewWithNamespace` calls. The app calls it at `user_service_memo_import.go:78`.
- **`aws-sdk-go-v2` checksum algorithms.go:98:** SHA-1 via `NewAlgorithmHash`, used by the S3 checksum middleware.
- **`aws-sdk-go-v2` ssocreds sso_cached_token.go:32:** SHA-1 for the cached token file name. `config` calls it at `resolve_credentials.go:239`.
- **`aws-sdk-go-v2` logincreds dpop.go:65:** ECDSA signing of a DPoP token. `config` reaches the login credentials provider.

**Unreachable**
- **`golang-jwt/jwt`:** The app only signs and verifies with HS256, and its key function rejects any other algorithm before verification. So the RSA, RSA-PSS, ECDSA and Ed25519 methods never run.
- **`google/uuid`:** The MD5 and SHA-1 variants have no caller in the app. `shortuuid` does not call them.
- **AWS and smithy:**
  - The smithy content-MD5 middleware is never added to the S3 stack; `s3` only removes it at `api_client.go:988`.
  - `computeMD5Checksum` in the aws checksum package has no caller.
  - `v4a` `VerifySignature` has no caller.
- **WebSocket libraries:**
  - `gorilla/websocket` is only imported by genai's live API.
  - `coder/websocket` is only imported by openai's websocket package.
  - `x/net/websocket` is not imported by anything.
- **Google auth and OAuth:**
  - The idtoken validators and the `internal/jwt` `VerifyJWS` have no caller on the app's path.
  - `x/oauth2/jws` is only used by the oauth2 jwt and google token sources, which genai does not use.
  - The enterprise-certificate-proxy pkcs11 code is a separate signer program.
- **`x/crypto`:** The `ssh`, `acme`, `otr`, `pkcs12`, `nacl`, `ed25519`, `curve25519` and `x509roots` packages are never imported by any package on the app's path.

I left out test helpers (`awstesting`, `acmetest`, `acmeprobe`), `generate-corpus` and the npm packages. I also left out the `elliptic.P256()` initialisation in aws `v4a` and the `x/crypto/ocsp` curve switch, which only name curves. I did not list the SSH-agent marshalling lines or the ML-KEM/ML-DSA code in `ssh`.

```json
{"claims": [
{"component":"github.com/lib/pq@v1.12.3","file":"conn.go","lines":[1482,1482],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql@v1.10.2","file":"auth.go","lines":[169,169],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql@v1.10.2","file":"auth.go","lines":[227,228],"algorithm":"RSA","what":"public-key-encryption","verdict":"reachable"},
{"component":"github.com/lithammer/shortuuid/v4@v4.3.0","file":"shortuuid.go","lines":[72,72],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/service/internal/checksum@v1.11.14","file":"algorithms.go","lines":[98,98],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/credentials@v1.21.4","file":"ssocreds/sso_cached_token.go","lines":[32,32],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/credentials@v1.21.4","file":"logincreds/dpop.go","lines":[65,65],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.3.1","file":"rsa.go","lines":[65,65],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.3.1","file":"rsa.go","lines":[88,88],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.3.1","file":"rsa_pss.go","lines":[103,103],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.3.1","file":"rsa_pss.go","lines":[127,127],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.3.1","file":"ecdsa.go","lines":[83,83],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.3.1","file":"ecdsa.go","lines":[111,111],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.3.1","file":"ed25519.go","lines":[49,49],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"github.com/google/uuid@v1.6.0","file":"hash.go","lines":[50,50],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/uuid@v1.6.0","file":"hash.go","lines":[58,58],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2/service/internal/checksum@v1.11.14","file":"algorithms.go","lines":[165,165],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/aws/smithy-go@v1.28.10","file":"transport/http/md5_checksum.go","lines":[13,13],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2/internal/v4a@v1.5.13","file":"internal/crypto/ecc.go","lines":[70,70],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/gorilla/websocket@v1.5.3","file":"util.go","lines":[20,20],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/coder/websocket@v1.8.15","file":"accept.go","lines":[373,373],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/net@v0.63.0","file":"websocket/hybi.go","lines":[391,391],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/oauth2@v0.38.0","file":"jws/jws.go","lines":[160,160],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/oauth2@v0.38.0","file":"jws/jws.go","lines":[179,179],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth@v0.23.1","file":"credentials/idtoken/validate.go","lines":[207,207],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth@v0.23.1","file":"credentials/idtoken/validate.go","lines":[242,242],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth@v0.23.1","file":"internal/jwt/jwt.go","lines":[195,195],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth@v0.23.1","file":"internal/jwt/jwt.go","lines":[202,202],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"google.golang.org/api@v0.293.0","file":"idtoken/validate.go","lines":[206,206],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"google.golang.org/api@v0.293.0","file":"idtoken/validate.go","lines":[234,234],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/googleapis/enterprise-certificate-proxy@v0.3.21","file":"internal/signer/linux/pkcs11/pkcs11.go","lines":[241,241],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"ssh/keys.go","lines":[601,601],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"ssh/keys.go","lines":[668,668],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"ssh/keys.go","lines":[764,764],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"ssh/keys.go","lines":[911,911],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"ssh/keys.go","lines":[1022,1022],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"ssh/keys.go","lines":[1725,1725],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"ssh/kex.go","lines":[226,226],"algorithm":"ECDH","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"ssh/kex.go","lines":[337,337],"algorithm":"ECDH","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"ssh/kex.go","lines":[474,474],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"ssh/kex.go","lines":[507,507],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"ssh/kex.go","lines":[551,551],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"ssh/mlkem.go","lines":[65,65],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"ssh/mlkem.go","lines":[122,122],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"acme/autocert/autocert.go","lines":[636,638],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"acme/autocert/autocert.go","lines":[940,940],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"acme/acme.go","lines":[787,787],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"otr/otr.go","lines":[1232,1232],"algorithm":"DSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"otr/otr.go","lines":[1242,1242],"algorithm":"DSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"otr/otr.go","lines":[1275,1278],"algorithm":"DSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"otr/otr.go","lines":[1086,1086],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"otr/otr.go","lines":[1221,1221],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"pkcs12/pbkdf.go","lines":[19,19],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"nacl/sign/sign.go","lines":[31,31],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"nacl/sign/sign.go","lines":[44,44],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"nacl/sign/sign.go","lines":[61,61],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"ed25519/ed25519.go","lines":[65,65],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"ed25519/ed25519.go","lines":[71,71],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"curve25519/curve25519.go","lines":[74,74],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"}
]}
```