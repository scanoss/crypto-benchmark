I traced reachability by hand from `app/cmd/memos`. There was no Go toolchain, and the inventory tool only lists npm packages, so I used the import graph plus the application's call sites. I did not build a function-level call graph. Where I call something reachable, that means the application imports the package and calls the entry function, or the call is wired into a client the application builds. I did not confirm every runtime branch.

**Reachable (a call path from the entry point runs it):**
- **shortuuid SHA-1:** `shortuuid.go:72` (`hashedUUID`) is reached through `shortuuid.NewWithNamespace`. The application calls it in `user_service_memo_import.go:78`.
- **lib/pq MD5:** `conn.go:1482` is the Postgres MD5 password handshake. The application imports the driver in `store/db/postgres`.
- **go-sql-driver/mysql SHA-1:** `auth.go:169` is the native-password scramble. The application imports the driver in `store/db/mysql`.
- **go-sql-driver/mysql RSA-OAEP with SHA-1:** `auth.go:227-228` is the `caching_sha2` password encryption.
- **aws-sdk-go-v2 SHA-1:** `checksum/algorithms.go:98` is the S3 checksum hash selector. The S3 provider calls it, but it only runs when the SHA-1 algorithm is chosen.
- **aws-sdk-go-v2 `ssocreds`, SHA-1:** `sso_cached_token.go:32` is reached from `config`'s credential resolution, which the S3 provider calls. In practice it only runs for SSO profiles.
- **aws-sdk-go-v2 `logincreds`, ECDSA:** `dpop.go:65` signs the DPoP proof. It is reached from `config`'s credential resolution and, in practice, only runs for login sessions.

**Unreachable (the package is imported, but nothing on a path from the entry point calls the code):**
- **golang-jwt/jwt v5:** the application only uses HS256 in `server/auth/token.go`, and its key function rejects any other algorithm.
  - RSA: `rsa.go:65` and `rsa.go:88`; `rsa_pss.go:103` and `rsa_pss.go:127`.
  - ECDSA: `ecdsa.go:83` and `ecdsa.go:111`.
  - Ed25519: `ed25519.go:49`.
- **google/uuid:** `NewMD5` (`hash.go:50`) and `NewSHA1` (`hash.go:58`) are never called.
- **aws-sdk-go-v2 `checksum`:** the MD5 in `algorithms.go:165` is a function with no callers.
- **aws smithy-go:** the MD5 in `md5_checksum.go:13` is only reached from `AddContentChecksumMiddleware`, which nothing calls.
- **aws-sdk-go-v2 `v4a`:** the ECDSA verify at `internal/crypto/ecc.go:70` has no caller.
- **gorilla/websocket and coder/websocket:** the SHA-1 accept-key code is at `gorilla/websocket/util.go:20` and `coder/websocket/accept.go:373`. It is only used for websocket live and realtime sessions, and the application never starts one.
- **cloud.google.com/go/auth:** the RSA/ECDSA verify at `internal/jwt/jwt.go:195` and `jwt.go:202` is only reached from the `idtoken` package, which isn't in the build.

**Unreachable (the application never imports the package):**
- **`idtoken` validation:** `cloud.google.com/go/auth/credentials/idtoken/validate.go:207` and `validate.go:242` (RSA, ECDSA), and `google.golang.org/api/idtoken/validate.go:206` and `validate.go:234`.
- **x/oauth2 `jws`:** `jws.go:160` and `jws.go:179` (RSA).
- **x/crypto `ssh`:**
  - `keys.go:601` (RSA verify).
  - `keys.go:668` (Ed25519 verify).
  - `keys.go:764` and `keys.go:911` (ECDSA verify).
  - `keys.go:1725` (MD5 fingerprint).
  - `kex.go:226` and `kex.go:337` (ECDH).
  - `kex.go:474` (X25519).
- **x/crypto `otr`:** `otr.go:1232` (DSA verify), `otr.go:1242` (DSA sign) and `otr.go:1278` (DSA key generation).
- **x/crypto `acme/autocert`:**
  - `autocert.go:636` (RSA key generation).
  - `autocert.go:638` (ECDSA key generation).
- **x/crypto key packages:**
  - `ed25519/ed25519.go:65` (Ed25519 sign).
  - `curve25519/curve25519.go:39` (X25519).
  - `nacl/sign/sign.go:44` (Ed25519 sign).
- **x/crypto `pkcs12`:** `pbkdf.go:19` (SHA-1).
- **x/net `websocket`:** `hybi.go:391` (SHA-1).
- **x/net `xsrftoken`:** `xsrf.go:47` (SHA-1).
- **enterprise-certificate-proxy `pkcs11`:** `pkcs11.go:241` (RSA-OAEP).

I left out ECDSA/RSA code under `acmetest`, `acmeprobe` and `awstesting`. Those are test or tool helpers, and the application doesn't import them. I also left out `protobuf`'s `generate-corpus` tool and other duplicate uses, so the unreachable list isn't exhaustive.

```json
{"claims": [
{"component": "github.com/lithammer/shortuuid/v4@v4.3.0", "file": "shortuuid.go", "lines": [72, 72], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "github.com/lib/pq@v1.12.3", "file": "conn.go", "lines": [1482, 1482], "algorithm": "MD5", "what": "hash", "verdict": "reachable"},
{"component": "github.com/go-sql-driver/mysql@v1.10.2", "file": "auth.go", "lines": [169, 169], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "github.com/go-sql-driver/mysql@v1.10.2", "file": "auth.go", "lines": [227, 228], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "reachable"},
{"component": "github.com/aws/aws-sdk-go-v2/service/internal/checksum@v1.11.14", "file": "algorithms.go", "lines": [98, 98], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "github.com/aws/aws-sdk-go-v2/credentials@v1.21.4", "file": "ssocreds/sso_cached_token.go", "lines": [32, 32], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "github.com/aws/aws-sdk-go-v2/credentials@v1.21.4", "file": "logincreds/dpop.go", "lines": [65, 65], "algorithm": "ECDSA", "what": "signature", "verdict": "reachable"},
{"component": "github.com/golang-jwt/jwt/v5@v5.3.1", "file": "rsa.go", "lines": [65, 65], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "github.com/golang-jwt/jwt/v5@v5.3.1", "file": "rsa.go", "lines": [88, 88], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "github.com/golang-jwt/jwt/v5@v5.3.1", "file": "rsa_pss.go", "lines": [103, 103], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "github.com/golang-jwt/jwt/v5@v5.3.1", "file": "rsa_pss.go", "lines": [127, 127], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "github.com/golang-jwt/jwt/v5@v5.3.1", "file": "ecdsa.go", "lines": [83, 83], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "github.com/golang-jwt/jwt/v5@v5.3.1", "file": "ecdsa.go", "lines": [111, 111], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "github.com/golang-jwt/jwt/v5@v5.3.1", "file": "ed25519.go", "lines": [49, 49], "algorithm": "Ed25519", "what": "signature", "verdict": "unreachable"},
{"component": "github.com/google/uuid@v1.6.0", "file": "hash.go", "lines": [50, 50], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "github.com/google/uuid@v1.6.0", "file": "hash.go", "lines": [58, 58], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "github.com/aws/aws-sdk-go-v2/service/internal/checksum@v1.11.14", "file": "algorithms.go", "lines": [165, 165], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "github.com/aws/smithy-go@v1.28.10", "file": "transport/http/md5_checksum.go", "lines": [13, 13], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "github.com/aws/aws-sdk-go-v2/internal/v4a@v1.5.13", "file": "internal/crypto/ecc.go", "lines": [70, 70], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "github.com/gorilla/websocket@v1.5.3", "file": "util.go", "lines": [20, 20], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "github.com/coder/websocket@v1.8.15", "file": "accept.go", "lines": [373, 373], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "cloud.google.com/go/auth@v0.23.1", "file": "internal/jwt/jwt.go", "lines": [195, 195], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "cloud.google.com/go/auth@v0.23.1", "file": "internal/jwt/jwt.go", "lines": [202, 202], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "cloud.google.com/go/auth@v0.23.1", "file": "credentials/idtoken/validate.go", "lines": [207, 207], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "cloud.google.com/go/auth@v0.23.1", "file": "credentials/idtoken/validate.go", "lines": [242, 242], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "google.golang.org/api@v0.293.0", "file": "idtoken/validate.go", "lines": [206, 206], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "google.golang.org/api@v0.293.0", "file": "idtoken/validate.go", "lines": [234, 234], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "golang.org/x/oauth2@v0.38.0", "file": "jws/jws.go", "lines": [160, 160], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "golang.org/x/oauth2@v0.38.0", "file": "jws/jws.go", "lines": [179, 179], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "golang.org/x/net@v0.63.0", "file": "websocket/hybi.go", "lines": [391, 391], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "golang.org/x/net@v0.63.0", "file": "xsrftoken/xsrf.go", "lines": [47, 47], "algorithm": "SHA-1", "what": "mac", "verdict": "unreachable"},
{"component": "golang.org/x/crypto@v0.59.0", "file": "ssh/keys.go", "lines": [601, 601], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "golang.org/x/crypto@v0.59.0", "file": "ssh/keys.go", "lines": [668, 668], "algorithm": "Ed25519", "what": "signature", "verdict": "unreachable"},
{"component": "golang.org/x/crypto@v0.59.0", "file": "ssh/keys.go", "lines": [764, 764], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "golang.org/x/crypto@v0.59.0", "file": "ssh/keys.go", "lines": [911, 911], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "golang.org/x/crypto@v0.59.0", "file": "ssh/keys.go", "lines": [1725, 1725], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "golang.org/x/crypto@v0.59.0", "file": "ssh/kex.go", "lines": [226, 226], "algorithm": "ECDH", "what": "key-exchange", "verdict": "unreachable"},
{"component": "golang.org/x/crypto@v0.59.0", "file": "ssh/kex.go", "lines": [337, 337], "algorithm": "ECDH", "what": "key-exchange", "verdict": "unreachable"},
{"component": "golang.org/x/crypto@v0.59.0", "file": "ssh/kex.go", "lines": [474, 474], "algorithm": "X25519", "what": "key-exchange", "verdict": "unreachable"},
{"component": "golang.org/x/crypto@v0.59.0", "file": "otr/otr.go", "lines": [1232, 1232], "algorithm": "DSA", "what": "signature", "verdict": "unreachable"},
{"component": "golang.org/x/crypto@v0.59.0", "file": "otr/otr.go", "lines": [1242, 1242], "algorithm": "DSA", "what": "signature", "verdict": "unreachable"},
{"component": "golang.org/x/crypto@v0.59.0", "file": "otr/otr.go", "lines": [1278, 1278], "algorithm": "DSA", "what": "key-generation", "verdict": "unreachable"},
{"component": "golang.org/x/crypto@v0.59.0", "file": "acme/autocert/autocert.go", "lines": [636, 636], "algorithm": "RSA", "what": "key-generation", "verdict": "unreachable"},
{"component": "golang.org/x/crypto@v0.59.0", "file": "acme/autocert/autocert.go", "lines": [638, 638], "algorithm": "ECDSA", "what": "key-generation", "verdict": "unreachable"},
{"component": "golang.org/x/crypto@v0.59.0", "file": "ed25519/ed25519.go", "lines": [65, 65], "algorithm": "Ed25519", "what": "signature", "verdict": "unreachable"},
{"component": "golang.org/x/crypto@v0.59.0", "file": "curve25519/curve25519.go", "lines": [39, 39], "algorithm": "X25519", "what": "key-exchange", "verdict": "unreachable"},
{"component": "golang.org/x/crypto@v0.59.0", "file": "nacl/sign/sign.go", "lines": [44, 44], "algorithm": "Ed25519", "what": "signature", "verdict": "unreachable"},
{"component": "golang.org/x/crypto@v0.59.0", "file": "pkcs12/pbkdf.go", "lines": [19, 19], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "github.com/googleapis/enterprise-certificate-proxy@v0.3.21", "file": "internal/signer/linux/pkcs11/pkcs11.go", "lines": [241, 241], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "unreachable"}
]}
```