I traced reachability by hand from `app/cmd/memos` using the app's imports and the dependency sources. The scanner's "unknown" findings are settled below, and I overrode it on gofakes3. I couldn't run a Go call graph, because no Go toolchain is installed here. The "reachable" calls are inferred from imports and call sites.

**Reachable from `cmd/memos`**
- `go-sql-driver/mysql` `auth.go`:
  - SHA-1 password scramble at line 169.
  - RSA-OAEP with SHA-1 at lines 227–228. The scanner missed the RSA use.
  - Ed25519 (MariaDB auth) at lines 237–259, built on `filippo.io/edwards25519`.
  - `store/db` imports the mysql driver, so these are reachable.
- `filippo.io/edwards25519`: `scalar.go:229` is reached from the mysql Ed25519 auth. The two point constants in `edwards25519.go` are built when the package initializes, so they run at startup.
- `lib/pq` `conn.go:1482`: MD5 for Postgres password auth.
- `lithammer/shortuuid` `shortuuid.go:72`: SHA-1, reached through `NewWithNamespace`, which the app's memo-import code calls.
- `aws-sdk-go-v2` S3 checksum `algorithms.go:98`: SHA-1, reached from S3 PutObject.
- `aws-sdk-go-v2/credentials` `logincreds/dpop.go:65`: ECDSA sign. It is reachable through the SDK's credential resolution, which the app's S3 setup calls.

**Unreachable**
- **golang-jwt**: the app only uses HS256, so none of the RSA, ECDSA or Ed25519 sign and verify code runs.
- **gofakes3**: the scanner marked these reachable, but I disagree. The app imports it only from `internal/testutil/fakes3`, which only test files import.
- **`x/crypto`, `x/mod`, `x/net`**: the app uses only `x/crypto/bcrypt`, `x/net/html` and `x/mod/semver`. No reachable package imports ssh, acme, otr, pkcs12, nacl, curve25519, `sumdb/note`, websocket or xsrftoken.
- **Everything else** is unreachable. That covers the Google auth and idtoken code, `oauth2/jws`, uuid, the websocket libraries, testcontainers, go-connections, go-winio, protobuf's corpus generator, and the AWS v4a, smithy and MD5 code paths the app doesn't call.

I left out type declarations, OCSP and SSH constant tables, and npm findings. They aren't calls, or aren't Go. The `ssh/keys.go` MD5 call and `ssh/agent/server.go` are unreachable, and I left some pure type conversions out of the claims.

```json
{"claims": [
{"component":"github.com/go-sql-driver/mysql","file":"auth.go","lines":[169,169],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql","file":"auth.go","lines":[227,227],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql","file":"auth.go","lines":[228,228],"algorithm":"RSA","what":"public-key-encryption","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql","file":"auth.go","lines":[237,237],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql","file":"auth.go","lines":[241,241],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql","file":"auth.go","lines":[247,247],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql","file":"auth.go","lines":[252,252],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql","file":"auth.go","lines":[259,259],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"filippo.io/edwards25519","file":"scalar.go","lines":[229,229],"algorithm":"Ed25519","what":"other","verdict":"reachable"},
{"component":"filippo.io/edwards25519","file":"edwards25519.go","lines":[67,69],"algorithm":"Ed25519","what":"other","verdict":"reachable"},
{"component":"filippo.io/edwards25519","file":"edwards25519.go","lines":[78,82],"algorithm":"Ed25519","what":"other","verdict":"reachable"},
{"component":"github.com/lib/pq","file":"conn.go","lines":[1482,1482],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"github.com/lithammer/shortuuid/v4","file":"shortuuid.go","lines":[72,72],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/service/internal/checksum","file":"algorithms.go","lines":[98,98],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/credentials","file":"logincreds/dpop.go","lines":[65,65],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},

{"component":"github.com/golang-jwt/jwt/v5","file":"rsa.go","lines":[65,65],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa.go","lines":[88,88],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa_pss.go","lines":[103,103],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa_pss.go","lines":[127,127],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ecdsa.go","lines":[83,83],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ecdsa.go","lines":[111,111],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ed25519.go","lines":[49,49],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},

{"component":"cloud.google.com/go/auth","file":"credentials/idtoken/validate.go","lines":[207,207],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth","file":"credentials/idtoken/validate.go","lines":[242,242],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth","file":"internal/jwt/jwt.go","lines":[195,195],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth","file":"internal/jwt/jwt.go","lines":[202,202],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"google.golang.org/api","file":"idtoken/validate.go","lines":[206,206],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"google.golang.org/api","file":"idtoken/validate.go","lines":[234,234],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/oauth2","file":"jws/jws.go","lines":[160,160],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/oauth2","file":"jws/jws.go","lines":[179,179],"algorithm":"RSA","what":"signature","verdict":"unreachable"},

{"component":"github.com/aws/aws-sdk-go-v2","file":"internal/awstesting/certificate_utils.go","lines":[82,82],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2","file":"internal/awstesting/certificate_utils.go","lines":[133,133],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2/internal/v4a","file":"internal/crypto/ecc.go","lines":[70,70],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2/credentials","file":"ssocreds/sso_cached_token.go","lines":[32,32],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2/service/internal/checksum","file":"algorithms.go","lines":[165,165],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/aws/smithy-go","file":"transport/http/md5_checksum.go","lines":[13,13],"algorithm":"MD5","what":"hash","verdict":"unreachable"},

{"component":"github.com/docker/go-connections","file":"tlsconfig/fixtures/generate.go","lines":[64,64],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/docker/go-connections","file":"tlsconfig/fixtures/generate.go","lines":[83,83],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/docker/go-connections","file":"tlsconfig/fixtures/generate.go","lines":[68,68],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/testcontainers/testcontainers-go","file":"docker_auth.go","lines":[173,173],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/microsoft/go-winio","file":"pkg/etw/provider.go","lines":[110,110],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/microsoft/go-winio","file":"pkg/guid/guid.go","lines":[68,68],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/microsoft/go-winio","file":"wim/wim.go","lines":[516,516],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/uuid","file":"hash.go","lines":[50,50],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/uuid","file":"hash.go","lines":[58,58],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/googleapis/enterprise-certificate-proxy","file":"internal/signer/linux/pkcs11/pkcs11.go","lines":[254,254],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/gorilla/websocket","file":"util.go","lines":[20,20],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/coder/websocket","file":"accept.go","lines":[373,373],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"google.golang.org/protobuf","file":"internal/cmd/generate-corpus/main.go","lines":[117,117],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"google.golang.org/protobuf","file":"internal/cmd/generate-corpus/main.go","lines":[125,125],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"google.golang.org/protobuf","file":"internal/cmd/generate-corpus/main.go","lines":[133,133],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},

{"component":"github.com/johannesboyne/gofakes3","file":"backend/s3afero/hash.go","lines":[18,18],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/johannesboyne/gofakes3","file":"backend/s3afero/multi.go","lines":[477,477],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/johannesboyne/gofakes3","file":"backend/s3afero/single.go","lines":[206,206],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/johannesboyne/gofakes3","file":"backend/s3afero/single.go","lines":[372,372],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/johannesboyne/gofakes3","file":"backend/s3bolt/backend.go","lines":[404,404],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/johannesboyne/gofakes3","file":"backend/s3mem/backend.go","lines":[274,274],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/johannesboyne/gofakes3","file":"hash.go","lines":[41,41],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/johannesboyne/gofakes3","file":"uploader.go","lines":[393,393],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/johannesboyne/gofakes3","file":"uploader.go","lines":[455,455],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/johannesboyne/gofakes3","file":"chunk.go","lines":[72,72],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},

{"component":"golang.org/x/mod","file":"sumdb/note/note.go","lines":[269,269],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/mod","file":"sumdb/note/note.go","lines":[318,318],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/mod","file":"sumdb/note/note.go","lines":[321,321],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/mod","file":"sumdb/note/note.go","lines":[352,352],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},

{"component":"golang.org/x/net","file":"websocket/hybi.go","lines":[391,391],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/net","file":"xsrftoken/xsrf.go","lines":[47,47],"algorithm":"HMAC","what":"mac","verdict":"unreachable"},

{"component":"golang.org/x/crypto","file":"acme/autocert/autocert.go","lines":[636,636],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"acme/autocert/internal/acmetest/ca.go","lines":[556,556],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[601,601],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"acme/acme.go","lines":[787,787],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"acme/autocert/autocert.go","lines":[638,638],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"acme/autocert/autocert.go","lines":[940,940],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"acme/autocert/internal/acmetest/ca.go","lines":[94,94],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"acme/autocert/internal/acmetest/ca.go","lines":[562,562],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"acme/internal/acmeprobe/prober.go","lines":[107,107],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"acme/internal/acmeprobe/prober.go","lines":[424,424],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[764,764],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[911,911],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[668,668],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[1022,1022],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ed25519/ed25519.go","lines":[51,51],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ed25519/ed25519.go","lines":[59,59],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ed25519/ed25519.go","lines":[65,65],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ed25519/ed25519.go","lines":[71,71],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"nacl/sign/sign.go","lines":[31,31],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"nacl/sign/sign.go","lines":[44,44],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"nacl/sign/sign.go","lines":[61,61],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"nacl/box/box.go","lines":[71,71],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"nacl/box/box.go","lines":[82,82],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/kex.go","lines":[474,474],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/kex.go","lines":[507,507],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/kex.go","lines":[551,551],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/mlkem.go","lines":[65,65],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/mlkem.go","lines":[122,122],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"curve25519/curve25519.go","lines":[40,40],"algorithm":"ECDH","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"curve25519/curve25519.go","lines":[79,79],"algorithm":"ECDH","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"curve25519/curve25519.go","lines":[83,83],"algorithm":"ECDH","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"curve25519/curve25519.go","lines":[87,87],"algorithm":"ECDH","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"otr/otr.go","lines":[1232,1232],"algorithm":"DSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"otr/otr.go","lines":[1242,1242],"algorithm":"DSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"otr/otr.go","lines":[1275,1275],"algorithm":"DSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"otr/otr.go","lines":[1278,1278],"algorithm":"DSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[1725,1725],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"otr/otr.go","lines":[897,897],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"otr/otr.go","lines":[1009,1009],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"otr/otr.go","lines":[1086,1086],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"otr/otr.go","lines":[1221,1221],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"pkcs12/mac.go","lines":[45,45],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"pkcs12/pbkdf.go","lines":[19,19],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/knownhosts/knownhosts.go","lines":[543,543],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/mac.go","lines":[79,79],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/mac.go","lines":[82,82],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"x509roots/nss/parser.go","lines":[99,99],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"}
]}
```