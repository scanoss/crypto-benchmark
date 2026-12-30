The application reaches 11 of the dependency uses of these algorithms, and never calls 34 others. This is a read of the code, not a call-graph run. There is no Go toolchain here, so I judged reachability by hand from the application's imports and call sites. The scanner inventory only covers the npm packages, so I found the Go uses by searching the dependency source.

**What the application actually calls**
- **JWT** (`golang-jwt/jwt`): the application only signs and checks HS256. The RSA, RSA-PSS, ECDSA and Ed25519 methods in that library are never run. This is the one judgement I'm less sure of. The method registry could let a static tool count them as reachable. The application's key function rejects any other algorithm before verification.
- **UUID**: the application calls `shortuuid.New` and `NewWithNamespace`. The namespace path hashes with SHA-1. `google/uuid`'s own `NewMD5` and `NewSHA1` are never called.
- **Databases**: the MySQL and Postgres drivers are linked in through `store/db`. MySQL password handshakes use SHA-1, RSA-OAEP and Ed25519. Postgres uses MD5 password auth.
- **S3 storage**: this pulls in the AWS SDK and `smithy-go`. I counted MD5 and SHA-1 checksums, the SSO cache-file SHA-1, the ECDSA-P256 key derivation for SigV4a, and the `logincreds` ES256 signing as reachable. These are linked statically from `config.LoadDefaultConfig` and the S3 client. They only run if the matching configuration is used.
- **Never reached**: the application imports `x/crypto` only for bcrypt. The ssh, acme, curve25519, ed25519 and nacl packages, the Google `idtoken` and auth JWT code, `oauth2/jws`, and the websocket packages are never imported on any path from the entry point. I didn't list every one of these, only the main call sites in `ssh`, `curve25519` and `ed25519`, so the unreachable list is not exhaustive.

I also left out the MD5 and SHA-1 uses in the npm packages (react-dom, uuid, leaflet.markercluster). They are JavaScript, not Go dependencies, and the scanner marks them unreachable.

```json
{"claims": [
{"component":"github.com/lithammer/shortuuid/v4@v4.3.0","file":"shortuuid.go","lines":[72,72],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql@v1.10.2","file":"auth.go","lines":[169,171],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql@v1.10.2","file":"auth.go","lines":[227,228],"algorithm":"RSA","what":"public-key-encryption","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql@v1.10.2","file":"auth.go","lines":[232,250],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"github.com/lib/pq@v1.12.3","file":"conn.go","lines":[1482,1483],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/credentials@v1.21.4","file":"ssocreds/sso_cached_token.go","lines":[32,32],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/credentials@v1.21.4","file":"logincreds/dpop.go","lines":[65,65],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/service/internal/checksum@v1.11.14","file":"algorithms.go","lines":[98,98],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/service/internal/checksum@v1.11.14","file":"algorithms.go","lines":[165,165],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"github.com/aws/smithy-go@v1.28.10","file":"transport/http/md5_checksum.go","lines":[13,13],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/internal/v4a@v1.5.13","file":"v4a.go","lines":[146,149],"algorithm":"ECDSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/internal/v4a@v1.5.13","file":"internal/crypto/ecc.go","lines":[70,70],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/google/uuid@v1.6.0","file":"hash.go","lines":[50,50],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/uuid@v1.6.0","file":"hash.go","lines":[58,58],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.3.1","file":"rsa.go","lines":[65,65],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.3.1","file":"rsa.go","lines":[88,88],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.3.1","file":"rsa_pss.go","lines":[103,103],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.3.1","file":"rsa_pss.go","lines":[127,127],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.3.1","file":"ecdsa.go","lines":[83,83],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.3.1","file":"ecdsa.go","lines":[111,111],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.3.1","file":"ed25519.go","lines":[49,49],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"github.com/coder/websocket@v1.8.15","file":"accept.go","lines":[373,373],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/gorilla/websocket@v1.5.3","file":"util.go","lines":[20,20],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/net@v0.63.0","file":"websocket/hybi.go","lines":[391,391],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth@v0.23.1","file":"credentials/idtoken/validate.go","lines":[207,207],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth@v0.23.1","file":"credentials/idtoken/validate.go","lines":[242,242],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth@v0.23.1","file":"internal/jwt/jwt.go","lines":[195,195],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth@v0.23.1","file":"internal/jwt/jwt.go","lines":[202,202],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"google.golang.org/api@v0.293.0","file":"idtoken/validate.go","lines":[206,206],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"google.golang.org/api@v0.293.0","file":"idtoken/validate.go","lines":[234,234],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/oauth2@v0.38.0","file":"jws/jws.go","lines":[160,160],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/oauth2@v0.38.0","file":"jws/jws.go","lines":[179,179],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"ssh/keys.go","lines":[601,601],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"ssh/keys.go","lines":[764,764],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"ssh/keys.go","lines":[668,668],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"ssh/keys.go","lines":[1725,1725],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"ssh/kex.go","lines":[226,226],"algorithm":"ECDH","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"ssh/kex.go","lines":[474,474],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"ssh/kex.go","lines":[507,507],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"ssh/mlkem.go","lines":[65,65],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"acme/autocert/autocert.go","lines":[636,638],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"acme/acme.go","lines":[787,787],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"curve25519/curve25519.go","lines":[39,39],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.59.0","file":"nacl/sign/sign.go","lines":[44,44],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"}
]}
```