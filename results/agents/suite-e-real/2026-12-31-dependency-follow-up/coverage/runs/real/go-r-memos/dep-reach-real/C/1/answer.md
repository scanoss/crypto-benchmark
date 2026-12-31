I traced this by reading the source, because the scanner returned no Go dependency data. I found 7 uses the application runs from `app/cmd/memos` and 28 it never reaches. I did not list the SSH, ACME, OCSP, PKCS#12, NaCl, OTR and cryptobyte code in `golang.org/x/crypto`. Nothing in the application's import graph reaches it.

**Reachable**
- **`lib/pq`:** `conn.go:1482` computes MD5 for Postgres password authentication. It is called from `auth` at line 1308.
- **`go-sql-driver/mysql`:**
  - `auth.go:169` hashes the password with SHA-1 (`scramblePassword`).
  - `auth.go:227-228` encrypts the password with RSA-OAEP and SHA-1.
  - `auth.go:434` and `auth.go:466` parse the server's RSA public key.
  - `auth.go:237-241` does the MariaDB Ed25519 authentication with `edwards25519`.
- **`shortuuid`:** `shortuuid.go:72` uses SHA-1. The application calls `NewWithNamespace`, which reaches it.
- **`aws-sdk-go-v2` S3 checksum:** `algorithms.go:98` creates a SHA-1 hasher. It is reachable from the S3 client's checksum middleware.
- **`aws-sdk-go-v2/internal/v4a`:** `v4a.go:146-150` builds a P-256 ECDSA key for SigV4a signing. The S3 client registers that signer, but the application's runtime options probably never select it.

**Unreachable**
- **`golang-jwt/jwt/v5`:** the application only uses HS256. The RSA, RSA-PSS, ECDSA and Ed25519 code is never called.
- **`google/uuid`:** `NewMD5` and `NewSHA1` in `hash.go` are never called. `shortuuid` uses only `uuid.New`.
- **`coder/websocket` `accept.go:373` and `gorilla/websocket` `util.go:20`:** both are SHA-1 for the WebSocket handshake. The only caller I found for gorilla is genai `Live.Connect` (`live.go:124`), which the application never calls. coder is used only by openai's websocket `Dial`, which is never called, so its server-side `accept.go` is never reached.
- **AWS:**
  - The S3 driver passes static credentials, so the SSO and login credential chain is skipped: `ssocreds` SHA-1 (`sso_cached_token.go:32`), `logincreds` ECDSA sign (`dpop.go:65`) and EC key parse (`dpop.go:83`).
  - `computeMD5Checksum` in the S3 checksum package has no callers.
  - The `smithy-go` MD5 middleware is added only by `AddContentChecksumMiddleware`, which nothing calls.
  - v4a `VerifySignature` (`ecc.go:70`) has no non-test caller.
- **Google auth:**
  - The application sets the Gemini backend with an API key, so the default-credentials branch in genai is not taken.
  - `idtoken` is not imported by anything reachable.
  - `VerifyJWS` has no callers.
  - Nothing reachable imports `oauth2/jws`, `s2a-go` or `enterprise-certificate-proxy`.
  - This is a runtime judgement, not a pure call graph. A static call graph would treat the default-credentials branch as reachable.
- **`golang.org/x/net`:** `websocket` and `xsrftoken` SHA-1 are not imported by the application.
- **`golang.org/x/crypto`:** the application imports only `bcrypt`. The `ed25519` and `curve25519` packages are unused.

```json
{"claims": [
{"component":"github.com/lib/pq","file":"conn.go","lines":[1482,1482],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql","file":"auth.go","lines":[169,169],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql","file":"auth.go","lines":[227,228],"algorithm":"RSA","what":"public-key-encryption","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql","file":"auth.go","lines":[227,227],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql","file":"auth.go","lines":[434,434],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql","file":"auth.go","lines":[466,466],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql","file":"auth.go","lines":[237,241],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"github.com/lithammer/shortuuid/v4","file":"shortuuid.go","lines":[72,72],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/service/internal/checksum","file":"algorithms.go","lines":[98,98],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/internal/v4a","file":"v4a.go","lines":[146,150],"algorithm":"ECDSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa.go","lines":[65,65],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa.go","lines":[88,88],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa_pss.go","lines":[103,103],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa_pss.go","lines":[127,127],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ecdsa.go","lines":[83,83],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ecdsa.go","lines":[111,111],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ed25519.go","lines":[49,49],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"github.com/google/uuid","file":"hash.go","lines":[50,50],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/uuid","file":"hash.go","lines":[58,58],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/coder/websocket","file":"accept.go","lines":[373,373],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/gorilla/websocket","file":"util.go","lines":[20,20],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/aws/smithy-go","file":"transport/http/md5_checksum.go","lines":[13,13],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2/service/internal/checksum","file":"algorithms.go","lines":[165,165],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2/credentials","file":"ssocreds/sso_cached_token.go","lines":[32,32],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2/credentials","file":"logincreds/dpop.go","lines":[65,65],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2/credentials","file":"logincreds/dpop.go","lines":[83,83],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2/internal/v4a","file":"internal/crypto/ecc.go","lines":[70,70],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth","file":"internal/jwt/jwt.go","lines":[195,195],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth","file":"internal/jwt/jwt.go","lines":[202,202],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth","file":"credentials/idtoken/validate.go","lines":[207,207],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth","file":"credentials/idtoken/validate.go","lines":[242,242],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"google.golang.org/api","file":"idtoken/validate.go","lines":[206,206],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"google.golang.org/api","file":"idtoken/validate.go","lines":[234,234],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/oauth2","file":"jws/jws.go","lines":[160,160],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/oauth2","file":"jws/jws.go","lines":[179,179],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/googleapis/enterprise-certificate-proxy","file":"internal/signer/linux/pkcs11/pkcs11.go","lines":[241,241],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"github.com/googleapis/enterprise-certificate-proxy","file":"internal/signer/linux/pkcs11/pkcs11.go","lines":[254,254],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/net","file":"websocket/hybi.go","lines":[391,391],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/net","file":"xsrftoken/xsrf.go","lines":[47,47],"algorithm":"SHA-1","what":"mac","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ed25519/ed25519.go","lines":[51,51],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ed25519/ed25519.go","lines":[65,65],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ed25519/ed25519.go","lines":[71,71],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"curve25519/curve25519.go","lines":[39,39],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"curve25519/curve25519.go","lines":[78,78],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"}
]}
```