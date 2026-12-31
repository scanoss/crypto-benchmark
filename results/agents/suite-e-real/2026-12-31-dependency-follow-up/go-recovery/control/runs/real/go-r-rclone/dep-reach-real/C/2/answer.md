I could classify only the findings the scanner marked "reachable" or "unreachable". It left about 150 uses as "unknown", so I did not claim those. I did not trace call paths myself. The verdicts are the scanner's call-graph results, and I didn't check them against source.

**Left out of the claims**
- **"Unknown" uses:** These include most of `golang.org/x/crypto` (ssh, otr, ocsp, acme, nacl), most of `go-crypto`'s OpenPGP signing and key generation, `golang-jwt` signing, and the `oci-go-sdk` signers. I can't tell you whether the application runs them.
- **Declarations and type conversions:** I left out variable declarations like `var k *rsa.PrivateKey` and conversions like `ed25519.PublicKey(...)`, because they aren't calls.
- **MD5/SHA-1 entries in `go-crypto` `config.go`/`hash.go`:** These look like constants or hash tables, so I left them out.
- **Python packages:** `botocore`, `httplib2` and `requests` appear in the inventory with MD5/SHA-1 uses, all marked unreachable. They aren't Go dependencies, so I left them out.

**Reachable**
- **RSA:**
  - `filen-sdk-go`: OAEP encrypt.
  - `go-crypto`: PKCS1v15 verify, reached via `go-srp` login.
  - `x/oauth2` `jws`: PKCS1v15 sign, reached via the Drive client's JWT access token.
  - `storj.io/common`: PSS verify.
- **ECC and DSA:**
  - `go-crypto`: Ed25519, Ed448 and ECDSA verify, plus DSA verify.
  - `storj.io/common`: ECDSA verify.
  - `x/crypto` `ssh/mldsa.go`: Ed25519 key from seed.
- **MD5:** `filen-sdk-go`, `rclone-adapter`, `go-srp`, `gofakes3` and `qingstor`.
- **SHA-1:**
  - `msal` (Azure auth library) service-fabric.
  - `filen-sdk-go`.
  - `rclone-adapter` (PBKDF2).
  - `x/crypto` `pkcs12`.
  - `x/net` websocket.
  - `uplink` (HMAC).

**Unreachable**
- **RSA, ECDSA, Ed25519:** The unreachable uses are in `golang-jwt`, `dongle`, `prometheus/common`, `aws-sdk-go-v2` (including its `v4a` module), `go-crypto` key generation, `x/oauth2` verify, `storj` piece keys and `cloud.google.com/go/auth`.
- **ECDH and X25519:** No ECDH or X25519 use was reachable. The unreachable ones are in `circl` hpke, `flynn/noise`, `go-crypto` curve25519 and `go-srp`.
- **MD5 and SHA-1:** Many hash uses in `aws`, `go-smb2` server, `dongle`, `resty`, `uuid`, `minio`, `swift`, `oci`, `go-winio`, `protobuf`, `otp` and `gofakes3` are unreachable.

```json
{"claims": [
{"component":"github.com/filenclouddienste/filen-sdk-go","file":"filen/crypto/crypto.go","lines":[525,525],"algorithm":"RSA","what":"public-key-encryption","verdict":"reachable"},
{"component":"github.com/protonmail/go-crypto","file":"openpgp/packet/public_key.go","lines":[1038,1038],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"golang.org/x/oauth2","file":"jws/jws.go","lines":[160,160],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"storj.io/common","file":"pkcrypto/signing.go","lines":[93,93],"algorithm":"RSA","what":"signature","verdict":"reachable"},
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
{"component":"github.com/protonmail/go-crypto","file":"openpgp/ed25519/ed25519.go","lines":[85,85],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"github.com/protonmail/go-crypto","file":"openpgp/ed448/ed448.go","lines":[89,89],"algorithm":"Ed448","what":"signature","verdict":"reachable"},
{"component":"github.com/protonmail/go-crypto","file":"openpgp/internal/ecc/generic.go","lines":[130,130],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/protonmail/go-crypto","file":"openpgp/packet/public_key.go","lines":[1050,1050],"algorithm":"DSA","what":"signature","verdict":"reachable"},
{"component":"storj.io/common","file":"pkcrypto/signing.go","lines":[83,83],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"ssh/mldsa.go","lines":[368,368],"algorithm":"Ed25519","what":"key","verdict":"reachable"},
{"component":"cloud.google.com/go/auth","file":"internal/jwt/jwt.go","lines":[202,202],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2/internal/v4a","file":"internal/crypto/ecc.go","lines":[70,70],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/dromara/dongle","file":"ed25519.go","lines":[50,50],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"github.com/dromara/dongle","file":"ed25519.go","lines":[69,69],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ecdsa.go","lines":[83,83],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ed25519.go","lines":[49,49],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"storj.io/common","file":"storj/piecekey.go","lines":[30,30],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"storj.io/common","file":"storj/piecekey.go","lines":[74,74],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"github.com/cloudflare/circl","file":"hpke/shortkem.go","lines":[50,50],"algorithm":"ECDH","what":"key-exchange","verdict":"unreachable"},
{"component":"github.com/cloudflare/circl","file":"hpke/xkem.go","lines":[35,35],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"github.com/flynn/noise","file":"cipher_suite.go","lines":[123,123],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"github.com/protonmail/go-crypto","file":"openpgp/internal/ecc/curve25519.go","lines":[152,152],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"github.com/protonmail/go-crypto","file":"openpgp/internal/ecc/curve25519.go","lines":[163,163],"algorithm":"X25519","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/protonmail/go-srp","file":"challenge.go","lines":[59,59],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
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
{"component":"github.com/aws/aws-sdk-go-v2/service/internal/checksum","file":"algorithms.go","lines":[165,165],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/cloudflare/circl","file":"tss/rsa/internal/pkcs1v15.go","lines":[45,45],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/cloudsoda/go-smb2","file":"internal/ntlm/server.go","lines":[194,194],"algorithm":"MD5","what":"mac","verdict":"unreachable"},
{"component":"github.com/cloudsoda/go-smb2","file":"internal/ntlm/server.go","lines":[245,245],"algorithm":"MD5","what":"mac","verdict":"unreachable"},
{"component":"github.com/colinmarc/hdfs/v2","file":"file_reader.go","lines":[99,99],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/dromara/dongle","file":"hash.go","lines":[56,56],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/dromara/dongle","file":"hmac.go","lines":[57,57],"algorithm":"MD5","what":"mac","verdict":"unreachable"},
{"component":"github.com/dromara/dongle","file":"rsa/rsa.go","lines":[223,223],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/go-resty/resty/v2","file":"digest.go","lines":[32,32],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/go-resty/resty/v2","file":"digest.go","lines":[33,33],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/go-resty/resty/v2","file":"digest.go","lines":[34,34],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/uuid","file":"hash.go","lines":[50,50],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/minio/md5-simd","file":"md5.go","lines":[42,42],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/minio/minio-go/v7","file":"utils.go","lines":[646,646],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/ncw/swift/v2","file":"swift.go","lines":[1566,1566],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/ncw/swift/v2","file":"swift.go","lines":[1669,1669],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/ncw/swift/v2","file":"swift.go","lines":[1681,1681],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/oracle/oci-go-sdk/v65","file":"common/auth/workload_identity_federation.go","lines":[178,178],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/oracle/oci-go-sdk/v65","file":"common/pkcs11auth/pkcs11.go","lines":[405,405],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/rclone/gofakes3","file":"uploader.go","lines":[655,655],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/azuread/microsoft-authentication-library-for-go","file":"apps/managedidentity/servicefabric.go","lines":[120,120],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/filenclouddienste/filen-sdk-go","file":"filen/crypto/crypto.go","lines":[516,516],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/filenclouddienste/filen-sdk-go","file":"filen/crypto/crypto.go","lines":[551,551],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/internxt/rclone-adapter","file":"crypto/crypto.go","lines":[122,122],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"pkcs12/mac.go","lines":[45,45],"algorithm":"SHA-1","what":"mac","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"pkcs12/pbkdf.go","lines":[19,19],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"golang.org/x/net","file":"websocket/hybi.go","lines":[391,391],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"storj.io/uplink","file":"download.go","lines":[183,183],"algorithm":"SHA-1","what":"mac","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/credentials","file":"ssocreds/sso_cached_token.go","lines":[32,32],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/cloudflare/circl","file":"tss/rsa/internal/pkcs1v15.go","lines":[49,49],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/dromara/dongle","file":"hash.go","lines":[66,66],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/dromara/dongle","file":"hmac.go","lines":[68,68],"algorithm":"SHA-1","what":"mac","verdict":"unreachable"},
{"component":"github.com/dromara/dongle","file":"rsa/rsa.go","lines":[223,223],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/uuid","file":"hash.go","lines":[58,58],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/microsoft/go-winio","file":"pkg/etw/provider.go","lines":[110,110],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/microsoft/go-winio","file":"pkg/guid/guid.go","lines":[68,68],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/microsoft/go-winio","file":"wim/wim.go","lines":[516,516],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/minio/minio-go/v7","file":"pkg/credentials/file_aws_credentials.go","lines":[279,279],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/minio/minio-go/v7","file":"pkg/signer/request-signature-v2.go","lines":[107,107],"algorithm":"SHA-1","what":"mac","verdict":"unreachable"},
{"component":"github.com/ncw/swift/v2","file":"largeobjects.go","lines":[50,50],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/ncw/swift/v2","file":"swift.go","lines":[1965,1965],"algorithm":"SHA-1","what":"mac","verdict":"unreachable"},
{"component":"github.com/ncw/swift/v2","file":"swifttest/server.go","lines":[1004,1004],"algorithm":"SHA-1","what":"mac","verdict":"unreachable"},
{"component":"github.com/rclone/gofakes3","file":"checksum.go","lines":[25,25],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"google.golang.org/protobuf","file":"internal/cmd/generate-corpus/main.go","lines":[117,117],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"google.golang.org/protobuf","file":"internal/cmd/generate-corpus/main.go","lines":[125,125],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"google.golang.org/protobuf","file":"internal/cmd/generate-corpus/main.go","lines":[133,133],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/pquerna/otp","file":"example/main.go","lines":[51,54],"algorithm":"SHA-1","what":"mac","verdict":"unreachable"},
{"component":"github.com/pquerna/otp","file":"example/main.go","lines":[72,72],"algorithm":"SHA-1","what":"mac","verdict":"unreachable"}
]}
```