Almost every Go-dependency use of these algorithms is a SHA-1 or MD5 hash, an RSA or ECDSA JWT or signature path, or Go-driver auth code. The inventory tool only covers npm packages, so I found the Go uses by grepping `deps/` and traced reachability by hand. There was no Go toolchain available, so I read import chains and call sites and did not build a call graph.

**Reachable**
- **`lithammer/shortuuid`** (`shortuuid.go:72`) hashes with SHA-1. The app calls `shortuuid.NewWithNamespace` in `importedUID`.
- **`lib/pq`** (`conn.go:1482`) hashes with MD5 for PostgreSQL password authentication, called from `conn.go:1308`.
- **`go-sql-driver/mysql`** (`auth.go`) is the MySQL driver:
  - SHA-1 for `scramblePassword`, called from `auth.go:310`.
  - RSA-OAEP with SHA-1 for `encryptPassword`, called from `auth.go:270` and `auth.go:331`.
- **`golang-jwt/jwt/v5`** is reachable only by dispatch. The app uses HS256 only, but the library registers its RSA, RSA-PSS, ECDSA and Ed25519 methods at init and calls them through an interface. I counted those methods as reachable, which is a judgement call. I did not find an Ed25519 sign call in the files I checked.
- **AWS SDK** is reachable from the S3 provider and the SDK config:
  - SHA-1 hashing in `checksum/algorithms.go:98`.
  - SHA-1 for the SSO token cache file name in `ssocreds/sso_cached_token.go:32`.
  - ECDSA P-256 signing for DPoP in `logincreds/dpop.go:65`. The `config` package pulls in `logincreds`.
  - P-256 key derivation for SigV4a in `v4a.go:146-150`.
- **`cloud.google.com/go/auth`**: `genai.NewClient` calls `credentials.DetectDefault`. That reaches `internal.ParseKey`, which tries RSA PKCS#1 (`internal.go:91`) and EC (`internal.go:92`) key parsing.

**Unreachable**
- **`google/uuid`** (`hash.go:50`, `hash.go:58`): `NewMD5` and `NewSHA1` are never called.
- **`aws/smithy-go`** (`md5_checksum.go:13`): the S3 client removes the content-checksum middleware, so nothing calls it.
- **AWS checksum MD5** (`checksum/algorithms.go:165`): `computeMD5Checksum` has no callers.
- **AWS v4a** (`ecc.go:70`): ECDSA verify has no callers.
- **`oauth2/jws`** (`jws.go:160`, `jws.go:179`): the app imports only the root `oauth2` package, not `jws`.
- **ID-token validation** (`cloud.google.com/go/auth` `idtoken/validate.go:207` and `:242`, `jwt.go:195` and `:202`; `google.golang.org/api` `idtoken/validate.go:206` and `:234`): nothing reaches the `idtoken` packages.
- **`gorilla/websocket`** (`util.go:20`): it is only used by the genai Live client, which the app never calls.
- **`coder/websocket`** (`accept.go:373`): this is the openai-go websocket package, which the app doesn't import.
- **`x/net`** (`xsrftoken/xsrf.go:47`, `websocket/hybi.go:391`): not imported.
- **`x/crypto`**: only `bcrypt` is imported. The SSH, agent and nacl code is not, so these are unreachable:
  - RSA, ECDSA and Ed25519 verify in `ssh/keys.go`.
  - X25519 in `ssh/kex.go` and `ssh/mlkem.go`.
  - MD5 fingerprint in `ssh/keys.go`.
  - Ed25519 in `nacl/sign` and `ed25519`.
  - RSA and ECDSA key generation in `acme`.

This list is not exhaustive. I did not claim:
- **`lib/pq` TLS client-certificate and `x509` parsing.**
- **jwt `*_utils.go` PEM key parsing.** These helpers are unreachable.
- **The `enterprise-certificate-proxy` and `s2a-go` type switches.**
- **Every remaining line in the SSH code.**

```json
{"claims": [
{"component":"github.com/lithammer/shortuuid/v4","file":"shortuuid.go","lines":[72,72],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/lib/pq","file":"conn.go","lines":[1482,1482],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql","file":"auth.go","lines":[169,169],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql","file":"auth.go","lines":[227,228],"algorithm":"RSA","what":"public-key-encryption","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa.go","lines":[65,65],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa.go","lines":[88,88],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa_pss.go","lines":[103,103],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa_pss.go","lines":[127,127],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ecdsa.go","lines":[83,83],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ecdsa.go","lines":[111,111],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ed25519.go","lines":[49,49],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/service/internal/checksum","file":"algorithms.go","lines":[98,98],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/credentials","file":"ssocreds/sso_cached_token.go","lines":[32,32],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/credentials","file":"logincreds/dpop.go","lines":[65,65],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/internal/v4a","file":"v4a.go","lines":[146,150],"algorithm":"ECDSA","what":"key-generation","verdict":"reachable"},
{"component":"cloud.google.com/go/auth","file":"internal/internal.go","lines":[91,91],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"cloud.google.com/go/auth","file":"internal/internal.go","lines":[92,92],"algorithm":"ECDSA","what":"key","verdict":"reachable"},
{"component":"github.com/google/uuid","file":"hash.go","lines":[50,50],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/uuid","file":"hash.go","lines":[58,58],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/aws/smithy-go","file":"transport/http/md5_checksum.go","lines":[13,13],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2/service/internal/checksum","file":"algorithms.go","lines":[165,165],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2/internal/v4a","file":"internal/crypto/ecc.go","lines":[70,70],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/oauth2","file":"jws/jws.go","lines":[160,160],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/oauth2","file":"jws/jws.go","lines":[179,179],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth","file":"credentials/idtoken/validate.go","lines":[207,207],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth","file":"credentials/idtoken/validate.go","lines":[242,242],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth","file":"internal/jwt/jwt.go","lines":[195,195],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth","file":"internal/jwt/jwt.go","lines":[202,202],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"google.golang.org/api","file":"idtoken/validate.go","lines":[206,206],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"google.golang.org/api","file":"idtoken/validate.go","lines":[234,234],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/gorilla/websocket","file":"util.go","lines":[20,20],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/coder/websocket","file":"accept.go","lines":[373,373],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/net","file":"xsrftoken/xsrf.go","lines":[47,47],"algorithm":"SHA-1","what":"mac","verdict":"unreachable"},
{"component":"golang.org/x/net","file":"websocket/hybi.go","lines":[391,391],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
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
{"component":"golang.org/x/crypto","file":"nacl/sign/sign.go","lines":[31,31],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"nacl/sign/sign.go","lines":[44,44],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"nacl/sign/sign.go","lines":[61,61],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"nacl/box/box.go","lines":[71,71],"algorithm":"X25519","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"nacl/box/box.go","lines":[82,82],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"acme/autocert/autocert.go","lines":[636,636],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"acme/autocert/autocert.go","lines":[638,638],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"acme/acme.go","lines":[787,787],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"}
]}
```