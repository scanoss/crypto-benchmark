I used the scanner's inventory and did not trace call paths myself. It marks each finding reachable, unreachable or unknown, and the verdicts below follow its marks. About 1,000 findings are marked "unknown", and I left those out because the scanner gives no call path for them. They include `golang.org/x/crypto/ssh` and `acme`, the `golang-jwt` signing code, and the OCI signer. A few other `x/crypto/ssh` findings (the key parsers) are reachable but are type or key-parsing mentions, not operations. I also left out Ed448, the Python packages, and findings that only name an algorithm in a constant, type or table.

**Reachable**

- **RSA:**
  - `filen-sdk-go` `filen/crypto/crypto.go:525` encrypts with OAEP.
  - `protonmail/go-crypto` `openpgp/packet/public_key.go:1038` verifies a signature.
  - `x/oauth2` `jws/jws.go:160` signs with PKCS1v15.
  - `storj.io/common` `pkcrypto/signing.go:93` verifies a PSS signature.
- **DSA:** `go-crypto` `public_key.go:1050` verifies a signature.
- **ECDSA:**
  - `go-crypto` `openpgp/internal/ecc/generic.go:130`.
  - `storj.io/common` `pkcrypto/signing.go:83`.
- **Ed25519:** `go-crypto` `openpgp/ed25519/ed25519.go:85` verifies.
- **ECDH and X25519:** nothing in the definite set is reachable.
- **MD5:** `filen-sdk-go`, `internxt/rclone-adapter`, `go-srp`, `rclone/gofakes3` (several places) and `qingstor-sdk-go`.
- **SHA-1:**
  - `msal-go` `servicefabric.go:120`.
  - `filen-sdk-go` `crypto.go:516` and `crypto.go:551`.
  - `internxt/rclone-adapter` `crypto.go:122`, a PBKDF2 call.
  - `x/crypto/pkcs12` `mac.go:45`, an HMAC, and `pbkdf.go:19`.
  - `x/net/websocket` `hybi.go:391`.
  - `storj.io/uplink` `download.go:183`, an HMAC.

**Unreachable** (the scanner found no call path)

- **RSA:** `cloud.google.com/go/auth`, `aws-sdk-go-v2` test utilities, `dongle`, `golang-jwt` (verify and PSS sign/verify), `prometheus/common` key generation, `go-crypto` key generation, `x/oauth2` verify, and `storj.io/common` key generation.
- **ECDSA and Ed25519:** `auth` jwt verify, `aws v4a` verify, `golang-jwt` ECDSA and Ed25519 verify, `dongle` Ed25519 sign and verify, and `storj` `piecekey` generate and verify.
- **X25519 and ECDH:** `circl` HPKE, `flynn/noise`, `go-crypto` curve25519, and `go-srp`.
- **MD5 and SHA-1:** `aws`, `go-smb2` NTLM, `hdfs`, `dongle`, `uuid`, `md5-simd`, `minio-go`, `ncw/swift`, `oci-go-sdk`, `gofakes3`, `go-winio` and `protobuf` tooling.

```json
{"claims": [
{"component":"github.com/filenclouddienste/filen-sdk-go","file":"filen/crypto/crypto.go","lines":[525,525],"algorithm":"RSA","what":"public-key-encryption","verdict":"reachable"},
{"component":"github.com/protonmail/go-crypto","file":"openpgp/packet/public_key.go","lines":[1038,1038],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"golang.org/x/oauth2","file":"jws/jws.go","lines":[160,160],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"storj.io/common","file":"pkcrypto/signing.go","lines":[93,93],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/protonmail/go-crypto","file":"openpgp/packet/public_key.go","lines":[1050,1050],"algorithm":"DSA","what":"signature","verdict":"reachable"},
{"component":"github.com/protonmail/go-crypto","file":"openpgp/internal/ecc/generic.go","lines":[130,130],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"storj.io/common","file":"pkcrypto/signing.go","lines":[83,83],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/protonmail/go-crypto","file":"openpgp/ed25519/ed25519.go","lines":[85,85],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"github.com/filenclouddienste/filen-sdk-go","file":"filen/crypto/crypto.go","lines":[558,558],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"github.com/filenclouddienste/filen-sdk-go","file":"filen/crypto/crypto.go","lines":[594,594],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"github.com/internxt/rclone-adapter","file":"crypto/crypto.go","lines":[28,28],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"github.com/protonmail/go-srp","file":"hash.go","lines":[125,125],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"github.com/rclone/gofakes3","file":"gofakes3.go","lines":[1720,1720],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"github.com/rclone/gofakes3","file":"hash.go","lines":[41,41],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"github.com/rclone/gofakes3","file":"s3mem/backend.go","lines":[239,239],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"github.com/rclone/gofakes3","file":"sse.go","lines":[49,49],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"github.com/rclone/gofakes3","file":"uploader.go","lines":[576,576],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"github.com/yunify/qingstor-sdk-go/v3","file":"request/builder/builder.go","lines":[381,381],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"github.com/azuread/microsoft-authentication-library-for-go","file":"apps/managedidentity/servicefabric.go","lines":[120,120],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/filenclouddienste/filen-sdk-go","file":"filen/crypto/crypto.go","lines":[516,516],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/filenclouddienste/filen-sdk-go","file":"filen/crypto/crypto.go","lines":[551,551],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/internxt/rclone-adapter","file":"crypto/crypto.go","lines":[122,122],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"pkcs12/mac.go","lines":[45,45],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"pkcs12/pbkdf.go","lines":[19,19],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"golang.org/x/net","file":"websocket/hybi.go","lines":[391,391],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"storj.io/uplink","file":"download.go","lines":[183,183],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},

{"component":"cloud.google.com/go/auth","file":"internal/jwt/jwt.go","lines":[195,195],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2","file":"internal/awstesting/certificate_utils.go","lines":[82,82],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2","file":"internal/awstesting/certificate_utils.go","lines":[133,133],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/dromara/dongle","file":"openssl/rsa.go","lines":[46,46],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/dromara/dongle","file":"rsa/rsa.go","lines":[83,83],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"github.com/dromara/dongle","file":"rsa/rsa.go","lines":[108,108],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"github.com/dromara/dongle","file":"rsa/rsa.go","lines":[134,134],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/dromara/dongle","file":"rsa/rsa.go","lines":[185,185],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/dromara/dongle","file":"rsa/rsa.go","lines":[204,204],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa.go","lines":[65,65],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa_pss.go","lines":[103,103],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa_pss.go","lines":[127,127],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/prometheus/common","file":"config/generate.go","lines":[78,78],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/prometheus/common","file":"config/generate.go","lines":[120,120],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/protonmail/go-crypto","file":"openpgp/key_generation.go","lines":[424,424],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/oauth2","file":"jws/jws.go","lines":[179,179],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"storj.io/common","file":"pkcrypto/signing.go","lines":[54,54],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth","file":"internal/jwt/jwt.go","lines":[202,202],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2/internal/v4a","file":"internal/crypto/ecc.go","lines":[70,70],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ecdsa.go","lines":[83,83],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/dromara/dongle","file":"ed25519.go","lines":[50,50],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"github.com/dromara/dongle","file":"ed25519.go","lines":[69,69],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ed25519.go","lines":[49,49],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"storj.io/common","file":"storj/piecekey.go","lines":[30,30],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"storj.io/common","file":"storj/piecekey.go","lines":[74,74],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"github.com/cloudflare/circl","file":"hpke/shortkem.go","lines":[50,50],"algorithm":"ECDH","what":"key-exchange","verdict":"unreachable"},
{"component":"github.com/cloudflare/circl","file":"hpke/xkem.go","lines":[35,35],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"github.com/flynn/noise","file":"cipher_suite.go","lines":[123,123],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"github.com/protonmail/go-crypto","file":"openpgp/internal/ecc/curve25519.go","lines":[152,152],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"github.com/protonmail/go-crypto","file":"openpgp/internal/ecc/curve25519.go","lines":[163,163],"algorithm":"X25519","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/protonmail/go-srp","file":"challenge.go","lines":[59,59],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2/service/internal/checksum","file":"algorithms.go","lines":[165,165],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/cloudsoda/go-smb2","file":"internal/ntlm/server.go","lines":[194,194],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/cloudsoda/go-smb2","file":"internal/ntlm/server.go","lines":[245,245],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/colinmarc/hdfs/v2","file":"file_reader.go","lines":[99,99],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/dromara/dongle","file":"hash.go","lines":[56,56],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/dromara/dongle","file":"hmac.go","lines":[57,57],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/uuid","file":"hash.go","lines":[50,50],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/minio/md5-simd","file":"md5.go","lines":[42,42],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/minio/minio-go/v7","file":"utils.go","lines":[646,646],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/ncw/swift/v2","file":"swift.go","lines":[1566,1566],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/ncw/swift/v2","file":"swift.go","lines":[1669,1669],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/ncw/swift/v2","file":"swift.go","lines":[1681,1681],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/oracle/oci-go-sdk/v65","file":"common/auth/workload_identity_federation.go","lines":[178,178],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/oracle/oci-go-sdk/v65","file":"common/pkcs11auth/pkcs11.go","lines":[405,405],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/rclone/gofakes3","file":"uploader.go","lines":[655,655],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2/credentials","file":"ssocreds/sso_cached_token.go","lines":[32,32],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/dromara/dongle","file":"hash.go","lines":[66,66],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/dromara/dongle","file":"hmac.go","lines":[68,68],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/uuid","file":"hash.go","lines":[58,58],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/microsoft/go-winio","file":"pkg/etw/provider.go","lines":[110,110],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/microsoft/go-winio","file":"pkg/guid/guid.go","lines":[68,68],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/microsoft/go-winio","file":"wim/wim.go","lines":[516,516],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/minio/minio-go/v7","file":"pkg/credentials/file_aws_credentials.go","lines":[279,279],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/minio/minio-go/v7","file":"pkg/signer/request-signature-v2.go","lines":[107,107],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/ncw/swift/v2","file":"largeobjects.go","lines":[50,50],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/ncw/swift/v2","file":"swift.go","lines":[1965,1965],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/ncw/swift/v2","file":"swifttest/server.go","lines":[1004,1004],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"google.golang.org/protobuf","file":"internal/cmd/generate-corpus/main.go","lines":[117,117],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"google.golang.org/protobuf","file":"internal/cmd/generate-corpus/main.go","lines":[125,125],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"google.golang.org/protobuf","file":"internal/cmd/generate-corpus/main.go","lines":[133,133],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"}
]}
```