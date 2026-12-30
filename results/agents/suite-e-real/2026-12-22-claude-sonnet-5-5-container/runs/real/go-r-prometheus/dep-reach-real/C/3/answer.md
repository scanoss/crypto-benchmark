I could not settle every use. The scanner marked 352 findings "unknown", and I did not trace those call paths. I left the ones I could not place out of the list below.

**What I checked.** I took the scanner's inventory of the dependencies and used its reachability result from `app/cmd/prometheus`. I read the source for one finding only, `golang-jwt/jwt/v5/rsa_utils.go`, to confirm the RSA key parse. I did not independently confirm any reachability verdict, and I did not trace any of the call chains.

**Reachable** (the scanner shows a call path from the entry point):
- **RSA signing:** `x/oauth2/jws/jws.go:160` signs with RSA PKCS#1 v1.5 using SHA-256. The path is the Google API transport, then the self-signed JWT token source, then `jws.Encode`.
- **RSA key parsing:** `golang-jwt/jwt/v5/rsa_utils.go:27-33` parses an RSA private key (`x509.ParsePKCS1PrivateKey`, then `x509.ParsePKCS8PrivateKey`). It is reached from the Stackit `KeyFlow.validate`.
- **RSA key parsing:** the scanner flags `oci-go-sdk/common/auth/certificate_retriever.go:66` as reachable. That line is only a `var privateKey *rsa.PrivateKey` declaration, so I did not report it as a call.
- **SHA-1:**
  - `aws-sdk-go-v2/credentials/ssocreds/sso_cached_token.go:32` is reachable.
  - `microsoft-authentication-library-for-go/.../servicefabric.go:120` is reachable, through the Azure managed identity credential.
  - `go-ovh/ovh/ovh.go:365` is reachable, via `NewRequest`.
- **HMAC-SHA1 and SHA-1 in PKCS#12 handling:** `x/crypto/pkcs12/mac.go:45` and `pkcs12/pbkdf.go:19` are reachable, through the Azure credential's PKCS#12 certificate loading.

**Unreachable** (the scanner finds no call path):
- **RSA:**
  - `go/auth/internal/jwt/jwt.go:195` (verify).
  - `jwt/v5/rsa.go:65` (verify).
  - `jwt/v5/rsa_pss.go:103` (PSS verify) and `jwt/v5/rsa_pss.go:127` (PSS sign).
  - `x/oauth2/jws/jws.go:179` (verify).
  - `miekg/dns/dnssec.go:441`, `dnssec_keygen.go:47` and `sig0.go:171`.
  - `gophercloud/.../servers/results.go:124` (PKCS#1 v1.5 decrypt).
  - `aws-sdk-go/service/cloudfront/sign/policy.go:205` (RSA-SHA1 sign).
  - Key generation in the `aws-sdk-go-v2`, `aws-sdk-go`, `docker/go-connections`, `gophercloud` acceptance tests, `prometheus/common/config/generate.go`, `x/crypto/acme/autocert/internal/acmetest/ca.go:556`, `oci-go-sdk/common/auth/federation_client.go:763`, and `client-go/util/cert/cert.go` (lines 173 and 206).
- **ECDSA:**
  - `go/auth/internal/jwt/jwt.go:202`, `aws-sdk-go-v2/credentials/logincreds/dpop.go:65`, `aws-sdk-go-v2/internal/v4a/internal/crypto/ecc.go:70`, `jwt/v5/ecdsa.go:83`.
  - `miekg/dns/dnssec.go:455`, `dnssec_keygen.go:61` and `sig0.go:178`.
  - Key generation in `docker/go-connections`, `acmetest/ca.go:562`, `acmeprobe/prober.go` (lines 107 and 424) and `client-go` (`certificate_manager.go:777`, `keyutil/key.go:46`).
- **Ed25519:**
  - `jwt/v5/ed25519.go:49`.
  - `hcloud-go/.../sshutil/ssh_key.go:17`.
  - `miekg/dns` (`dnssec.go:466`, `dnssec_keygen.go:68`, `dnssec_keyscan.go:140`, `sig0.go:186`).
  - `x/crypto` (`ed25519/ed25519.go:51`, `nacl/sign/sign.go:31`, `ssh/mldsa.go:340`).
- **X25519:**
  - `x/crypto/nacl/box/box.go:71`.
  - `x/crypto/ssh/kex.go` (lines 474, 507 and 551).
  - `x/crypto/ssh/mlkem.go` (lines 65 and 122).
- **ECDH:** `x/crypto/curve25519/curve25519.go:40-44`.
- **MD5:**
  - `aws-sdk-go` (`content_md5.go:43`, `body_hash.go` lines 47 and 160, `sse.go:80`, `sqs/checksums.go:102`).
  - `go-resty/digest.go` (lines 32-34).
  - `google/uuid/hash.go:50`.
  - `gophercloud/.../objects/requests.go:241`.
  - `hcloud-go/.../ssh_key.go:89`.
  - `oci-go-sdk` (`workload_identity_federation.go:178`, `pkcs11.go:405`, `multipart_manifest.go:149`).
  - `libopenapi-validator/.../load_schema.go` (lines 63 and 66).
  - `x/crypto/ssh/keys.go:1753`.
- **SHA-1 and HMAC-SHA1:**
  - `aws-sdk-go` (`ssocreds/provider.go:149`, `sso_cached_token.go:31`, `cloudfront/sign/policy.go:200`).
  - `go-zookeeper/zk/util.go:29`.
  - `google/uuid/hash.go:58`.
  - `gophercloud/.../objects/requests.go:648`.
  - `go-winio` (`etw/provider.go:108`, `guid/guid.go:68`, `wim/wim.go:512`).
  - `miekg/dns/nsecx.go:29`.
  - `objx/security.go:10`.
  - `x/crypto/ssh/mac.go` (lines 79 and 82).
- **DSA, ECDH, Ed25519, X25519, MD5 and SHA-1 at declaration or constant lines:** I did not report these, because a type, constant or map entry is not a use.

**Left out as unknown.** These all have an "unknown" scanner result:
- **DSA:** all four, in `x/crypto/otr/otr.go` (lines 1232, 1242, 1275, 1278).
- **Elliptic curve:** most `x/crypto` signing and verification (`ssh/keys.go`, `ssh/mldsa.go`, `ed25519/`, `nacl/`), `curve25519`, the ACME/autocert key generation, and the ECDSA in `go/auth`, `google.golang.org/api` and `jwt/v5`.
- **RSA:** the `oci-go-sdk` signing and key generation, and `jwt/v5` signing.
- **MD5 and SHA-1:** `smithy-go`, `alertmanager`, `gorilla/websocket`, `miekg/dns` TSIG, `x/net`, `x/crypto/otr`, `x/crypto/ssh` and others.

```json
{"claims": [
{"component":"golang.org/x/oauth2@v0.38.0","file":"jws/jws.go","lines":[160,160],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.3.1","file":"rsa_utils.go","lines":[27,33],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/credentials@v1.21.4","file":"ssocreds/sso_cached_token.go","lines":[32,32],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/azuread/microsoft-authentication-library-for-go@v1.10.1","file":"apps/managedidentity/servicefabric.go","lines":[120,120],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/ovh/go-ovh@v1.10.0","file":"ovh/ovh.go","lines":[365,365],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"golang.org/x/crypto@v0.60.0","file":"pkcs12/mac.go","lines":[45,45],"algorithm":"HMAC","what":"mac","verdict":"reachable"},
{"component":"golang.org/x/crypto@v0.60.0","file":"pkcs12/pbkdf.go","lines":[19,19],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"cloud.google.com/go/auth@v0.24.1-0.20261001053825-dbc26066f70a","file":"internal/jwt/jwt.go","lines":[195,195],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth@v0.24.1-0.20261001053825-dbc26066f70a","file":"internal/jwt/jwt.go","lines":[202,202],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2@v1.48.1","file":"internal/awstesting/certificate_utils.go","lines":[82,82],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2@v1.48.1","file":"internal/awstesting/certificate_utils.go","lines":[133,133],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go@v1.55.8","file":"awstesting/certificate_utils.go","lines":[83,83],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go@v1.55.8","file":"awstesting/certificate_utils.go","lines":[134,134],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go@v1.55.8","file":"service/cloudfront/sign/policy.go","lines":[205,205],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go@v1.55.8","file":"service/cloudfront/sign/policy.go","lines":[200,200],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/docker/go-connections@v0.8.2","file":"tlsconfig/fixtures/generate.go","lines":[64,64],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/docker/go-connections@v0.8.2","file":"tlsconfig/fixtures/generate.go","lines":[83,83],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/docker/go-connections@v0.8.2","file":"tlsconfig/fixtures/generate.go","lines":[68,68],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.3.1","file":"rsa.go","lines":[65,65],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.3.1","file":"rsa_pss.go","lines":[103,103],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.3.1","file":"rsa_pss.go","lines":[127,127],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.3.1","file":"ecdsa.go","lines":[83,83],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.3.1","file":"ed25519.go","lines":[49,49],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"github.com/gophercloud/gophercloud/v2@v2.16.0","file":"internal/acceptance/openstack/compute/v2/compute.go","lines":[183,183],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/gophercloud/gophercloud/v2@v2.16.0","file":"internal/acceptance/openstack/keymanager/v1/keymanager.go","lines":[664,664],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/gophercloud/gophercloud/v2@v2.16.0","file":"internal/acceptance/openstack/keymanager/v1/keymanager.go","lines":[715,715],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/gophercloud/gophercloud/v2@v2.16.0","file":"openstack/compute/v2/servers/results.go","lines":[124,124],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"github.com/miekg/dns@v1.1.73","file":"dnssec.go","lines":[441,441],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/miekg/dns@v1.1.73","file":"dnssec_keygen.go","lines":[47,47],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/miekg/dns@v1.1.73","file":"sig0.go","lines":[171,171],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/miekg/dns@v1.1.73","file":"dnssec.go","lines":[455,455],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/miekg/dns@v1.1.73","file":"dnssec_keygen.go","lines":[61,61],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/miekg/dns@v1.1.73","file":"sig0.go","lines":[178,178],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/miekg/dns@v1.1.73","file":"dnssec.go","lines":[466,466],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"github.com/miekg/dns@v1.1.73","file":"dnssec_keygen.go","lines":[68,68],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/miekg/dns@v1.1.73","file":"dnssec_keyscan.go","lines":[140,140],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/miekg/dns@v1.1.73","file":"sig0.go","lines":[186,186],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"github.com/miekg/dns@v1.1.73","file":"nsecx.go","lines":[29,29],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/oracle/oci-go-sdk/v65@v65.132.0","file":"common/auth/federation_client.go","lines":[763,763],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/prometheus/common@v0.74.0","file":"config/generate.go","lines":[78,78],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/prometheus/common@v0.74.0","file":"config/generate.go","lines":[120,120],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.60.0","file":"acme/autocert/internal/acmetest/ca.go","lines":[556,556],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.60.0","file":"acme/autocert/internal/acmetest/ca.go","lines":[562,562],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.60.0","file":"acme/internal/acmeprobe/prober.go","lines":[107,107],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.60.0","file":"acme/internal/acmeprobe/prober.go","lines":[424,424],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/oauth2@v0.38.0","file":"jws/jws.go","lines":[179,179],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2/credentials@v1.21.4","file":"logincreds/dpop.go","lines":[65,65],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2/internal/v4a@v1.5.13","file":"internal/crypto/ecc.go","lines":[70,70],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/hetznercloud/hcloud-go/v2@v2.53.0","file":"hcloud/exp/kit/sshutil/ssh_key.go","lines":[17,17],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/hetznercloud/hcloud-go/v2@v2.53.0","file":"hcloud/exp/kit/sshutil/ssh_key.go","lines":[89,89],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.60.0","file":"ed25519/ed25519.go","lines":[51,51],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.60.0","file":"nacl/sign/sign.go","lines":[31,31],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.60.0","file":"ssh/mldsa.go","lines":[340,340],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.60.0","file":"nacl/box/box.go","lines":[71,71],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.60.0","file":"ssh/kex.go","lines":[474,474],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.60.0","file":"ssh/kex.go","lines":[507,507],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.60.0","file":"ssh/kex.go","lines":[551,551],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.60.0","file":"ssh/mlkem.go","lines":[65,65],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.60.0","file":"ssh/mlkem.go","lines":[122,122],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.60.0","file":"curve25519/curve25519.go","lines":[40,44],"algorithm":"ECDH","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.60.0","file":"ssh/keys.go","lines":[1753,1753],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.60.0","file":"ssh/mac.go","lines":[79,79],"algorithm":"HMAC","what":"mac","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.60.0","file":"ssh/mac.go","lines":[82,82],"algorithm":"HMAC","what":"mac","verdict":"unreachable"},
{"component":"k8s.io/client-go@v0.37.3","file":"util/cert/cert.go","lines":[173,173],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"k8s.io/client-go@v0.37.3","file":"util/cert/cert.go","lines":[206,206],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"k8s.io/client-go@v0.37.3","file":"util/certificate/certificate_manager.go","lines":[777,777],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"k8s.io/client-go@v0.37.3","file":"util/keyutil/key.go","lines":[46,46],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go@v1.55.8","file":"private/checksum/content_md5.go","lines":[43,43],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go@v1.55.8","file":"service/s3/body_hash.go","lines":[47,47],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go@v1.55.8","file":"service/s3/body_hash.go","lines":[160,160],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go@v1.55.8","file":"service/s3/sse.go","lines":[80,80],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go@v1.55.8","file":"service/sqs/checksums.go","lines":[102,102],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/go-resty/resty/v2@v2.17.2","file":"digest.go","lines":[32,34],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/uuid@v1.6.0","file":"hash.go","lines":[50,50],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/uuid@v1.6.0","file":"hash.go","lines":[58,58],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/gophercloud/gophercloud/v2@v2.16.0","file":"openstack/objectstorage/v1/objects/requests.go","lines":[241,241],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/gophercloud/gophercloud/v2@v2.16.0","file":"openstack/objectstorage/v1/objects/requests.go","lines":[648,648],"algorithm":"HMAC","what":"mac","verdict":"unreachable"},
{"component":"github.com/oracle/oci-go-sdk/v65@v65.132.0","file":"common/auth/workload_identity_federation.go","lines":[178,178],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/oracle/oci-go-sdk/v65@v65.132.0","file":"common/pkcs11auth/pkcs11.go","lines":[405,405],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/oracle/oci-go-sdk/v65@v65.132.0","file":"objectstorage/transfer/multipart_manifest.go","lines":[149,149],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/pb33f/libopenapi-validator@v0.16.5","file":"schema_validation/openapi_schemas/load_schema.go","lines":[63,63],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/pb33f/libopenapi-validator@v0.16.5","file":"schema_validation/openapi_schemas/load_schema.go","lines":[66,66],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go@v1.55.8","file":"aws/credentials/ssocreds/provider.go","lines":[149,149],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go@v1.55.8","file":"aws/credentials/ssocreds/sso_cached_token.go","lines":[31,31],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/go-zookeeper/zk@v1.0.4","file":"util.go","lines":[29,29],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/microsoft/go-winio@v0.6.4","file":"pkg/etw/provider.go","lines":[108,108],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/microsoft/go-winio@v0.6.4","file":"pkg/guid/guid.go","lines":[68,68],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/microsoft/go-winio@v0.6.4","file":"wim/wim.go","lines":[512,512],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/stretchr/objx@v0.5.3","file":"security.go","lines":[10,10],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"}
]}
```