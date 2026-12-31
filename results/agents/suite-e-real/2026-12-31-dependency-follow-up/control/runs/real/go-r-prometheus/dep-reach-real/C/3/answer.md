I found 48 uses of the requested algorithms in dependencies where the application's entry point reaches a call, and 98 where it doesn't. The scanner left many findings as "unknown", and I settled those from the source and the import graph. I did not trace every call path through the code, so the reachable verdicts rest on static reasoning.

**Reachable from `app/cmd/prometheus`**
- **RSA signing and key parsing:**
  - `golang-jwt/jwt/v5`: the STACKIT key flow builds an RS512 token, signs it (`rsa.go:88`) and parses the RSA key (`rsa_utils.go`).
  - `golang.org/x/oauth2/jws`: PKCS1v15 signing at `jws.go:160`.
  - OCI SDK: request signing (`http_signer.go:301,303`) and session-key generation (`federation_client.go:701`).
- **SHA-1 and HMAC-SHA1:**
  - `x/crypto/pkcs12`: reached from the Azure environment credential.
  - MSAL: the certificate thumbprint.
  - `go-ovh`: the request signature.
  - aws-sdk-go-v2: the SSO token cache path, reached through `config`.
  - gophercloud: the `ec2tokens` and `oauth1` helpers.
  - `youmark/pkcs8`: the PBKDF2 hash.
  - `miekg/dns`: TSIG HMAC-SHA1, reached through the DNS client.

**Never reached**
- **x/crypto packages nothing reachable imports:** `ssh`, `otr`, `acme/autocert`, `nacl`, `curve25519`, `ed25519`, `x/net/websocket` and `xsrftoken`. This covers all the DSA, X25519, ECDH and SSH/OTR/ACME uses.
- **Other unreachable uses:**
  - Code in `miekg/dns` for DNSSEC, key generation and SIG(0).
  - `idtoken` validation in both Google modules (nothing imports it).
  - The jwt ECDSA, RSA-PSS and Ed25519 methods.
  - Test, fixture and cert-generation helpers.
  - AWS S3 and SQS MD5, the AWS v4a `ecc.go` verify and the AWS `dpop.go` ECDSA sign.
  - The Nomad websocket exec path.
- **MD5:** every MD5 use in a dependency is unreachable.

**Excluded**
- **npm packages:** `react-dom`, `undici` and `vitest` also use MD5 and SHA-1. I left them out because the application is Go.
- **Not calls:** I left out constants, type declarations and function-value references, such as the `crypto.SHA1` entries in `dnssec.go`, the OCSP tables, SSH `hashFunc` entries and the `md5.New` map entries in `resty`. These are not uses by your definition.
- **Not in the claims:** `x/crypto/ssh/agent/server.go` and one `ssh/keys.go` line convert to `ed25519` types without a cryptographic call, so they aren't claims. Two other `ed25519.PrivateKey`/`PublicKey` conversion sites are in the block as unreachable; they are type conversions at best, so ignore them.

```json
{"claims": [
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa_utils.go","lines":[27,28],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa.go","lines":[88,88],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/stackitcloud/stackit-sdk-go/core","file":"clients/key_flow.go","lines":[375,377],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"golang.org/x/oauth2","file":"jws/jws.go","lines":[160,160],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/oracle/oci-go-sdk/v65","file":"common/http_signer.go","lines":[301,301],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/oracle/oci-go-sdk/v65","file":"common/http_signer.go","lines":[303,303],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/oracle/oci-go-sdk/v65","file":"common/auth/federation_client.go","lines":[701,701],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/youmark/pkcs8","file":"kdf_pbkdf2.go","lines":[30,30],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"pkcs12/mac.go","lines":[45,45],"algorithm":"HMAC","what":"mac","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"pkcs12/pbkdf.go","lines":[19,19],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/AzureAD/microsoft-authentication-library-for-go","file":"apps/internal/oauth/ops/accesstokens/accesstokens.go","lines":[161,161],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/AzureAD/microsoft-authentication-library-for-go","file":"apps/managedidentity/servicefabric.go","lines":[120,120],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/ovh/go-ovh","file":"ovh/ovh.go","lines":[365,365],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/credentials","file":"ssocreds/sso_cached_token.go","lines":[32,32],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/gophercloud/gophercloud/v2","file":"openstack/identity/v3/ec2tokens/requests.go","lines":[336,336],"algorithm":"HMAC","what":"mac","verdict":"reachable"},
{"component":"github.com/gophercloud/gophercloud/v2","file":"openstack/identity/v3/oauth1/requests.go","lines":[567,567],"algorithm":"HMAC","what":"mac","verdict":"reachable"},
{"component":"github.com/miekg/dns","file":"tsig.go","lines":[46,46],"algorithm":"HMAC","what":"mac","verdict":"reachable"},

{"component":"github.com/miekg/dns","file":"dnssec.go","lines":[441,441],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/miekg/dns","file":"dnssec.go","lines":[455,455],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/miekg/dns","file":"dnssec.go","lines":[466,466],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"github.com/miekg/dns","file":"dnssec_keygen.go","lines":[47,47],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/miekg/dns","file":"dnssec_keygen.go","lines":[61,61],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/miekg/dns","file":"dnssec_keygen.go","lines":[68,68],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/miekg/dns","file":"dnssec_keyscan.go","lines":[140,140],"algorithm":"Ed25519","what":"key","verdict":"unreachable"},
{"component":"github.com/miekg/dns","file":"sig0.go","lines":[171,171],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/miekg/dns","file":"sig0.go","lines":[178,178],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/miekg/dns","file":"sig0.go","lines":[186,186],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"github.com/miekg/dns","file":"nsecx.go","lines":[29,29],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth","file":"credentials/idtoken/validate.go","lines":[207,207],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth","file":"credentials/idtoken/validate.go","lines":[242,242],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth","file":"internal/jwt/jwt.go","lines":[195,195],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth","file":"internal/jwt/jwt.go","lines":[202,202],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"google.golang.org/api","file":"idtoken/validate.go","lines":[206,206],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"google.golang.org/api","file":"idtoken/validate.go","lines":[242,242],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/oauth2","file":"jws/jws.go","lines":[179,179],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa.go","lines":[65,65],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa_pss.go","lines":[103,103],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa_pss.go","lines":[127,127],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ecdsa.go","lines":[83,83],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ecdsa.go","lines":[111,111],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ed25519.go","lines":[49,49],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2","file":"internal/awstesting/certificate_utils.go","lines":[82,82],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2","file":"internal/awstesting/certificate_utils.go","lines":[133,133],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2/credentials","file":"logincreds/dpop.go","lines":[65,65],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2/internal/v4a","file":"internal/crypto/ecc.go","lines":[70,70],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/aws/smithy-go","file":"transport/http/md5_checksum.go","lines":[13,13],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go","file":"awstesting/certificate_utils.go","lines":[83,83],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go","file":"awstesting/certificate_utils.go","lines":[134,134],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go","file":"service/cloudfront/sign/policy.go","lines":[200,200],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go","file":"service/cloudfront/sign/policy.go","lines":[205,205],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go","file":"aws/credentials/ssocreds/provider.go","lines":[149,149],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go","file":"aws/credentials/ssocreds/sso_cached_token.go","lines":[31,31],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go","file":"private/checksum/content_md5.go","lines":[43,43],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go","file":"service/s3/body_hash.go","lines":[47,47],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go","file":"service/s3/body_hash.go","lines":[160,160],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go","file":"service/s3/sse.go","lines":[80,80],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go","file":"service/sqs/checksums.go","lines":[102,102],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/docker/go-connections","file":"tlsconfig/fixtures/generate.go","lines":[64,64],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/docker/go-connections","file":"tlsconfig/fixtures/generate.go","lines":[68,68],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/docker/go-connections","file":"tlsconfig/fixtures/generate.go","lines":[83,83],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/google/uuid","file":"hash.go","lines":[50,50],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/uuid","file":"hash.go","lines":[58,58],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/go-zookeeper/zk","file":"util.go","lines":[29,29],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/googleapis/enterprise-certificate-proxy","file":"internal/signer/linux/pkcs11/pkcs11.go","lines":[254,254],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/gophercloud/gophercloud/v2","file":"internal/acceptance/openstack/compute/v2/compute.go","lines":[183,183],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/gophercloud/gophercloud/v2","file":"internal/acceptance/openstack/keymanager/v1/keymanager.go","lines":[664,664],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/gophercloud/gophercloud/v2","file":"internal/acceptance/openstack/keymanager/v1/keymanager.go","lines":[715,715],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/gophercloud/gophercloud/v2","file":"openstack/compute/v2/servers/results.go","lines":[124,124],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"github.com/gophercloud/gophercloud/v2","file":"openstack/objectstorage/v1/objects/requests.go","lines":[241,241],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/gophercloud/gophercloud/v2","file":"openstack/objectstorage/v1/objects/requests.go","lines":[648,648],"algorithm":"HMAC","what":"mac","verdict":"unreachable"},
{"component":"github.com/gorilla/websocket","file":"util.go","lines":[20,20],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/hetznercloud/hcloud-go/v2","file":"hcloud/exp/kit/sshutil/ssh_key.go","lines":[17,17],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/hetznercloud/hcloud-go/v2","file":"hcloud/exp/kit/sshutil/ssh_key.go","lines":[89,89],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/microsoft/go-winio","file":"pkg/etw/provider.go","lines":[108,108],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/microsoft/go-winio","file":"pkg/guid/guid.go","lines":[68,68],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/microsoft/go-winio","file":"wim/wim.go","lines":[512,512],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/oracle/oci-go-sdk/v65","file":"common/auth/federation_client.go","lines":[763,763],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/oracle/oci-go-sdk/v65","file":"common/auth/federation_client.go","lines":[961,961],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/oracle/oci-go-sdk/v65","file":"common/auth/workload_identity_federation.go","lines":[178,178],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/oracle/oci-go-sdk/v65","file":"common/pkcs11auth/pkcs11.go","lines":[405,405],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/oracle/oci-go-sdk/v65","file":"objectstorage/transfer/multipart_manifest.go","lines":[149,149],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/pb33f/libopenapi-validator","file":"schema_validation/openapi_schemas/load_schema.go","lines":[63,63],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/pb33f/libopenapi-validator","file":"schema_validation/openapi_schemas/load_schema.go","lines":[66,66],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/prometheus/alertmanager","file":"config/coordinator.go","lines":[181,181],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/prometheus/common","file":"config/generate.go","lines":[78,78],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/prometheus/common","file":"config/generate.go","lines":[120,120],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/stretchr/objx","file":"security.go","lines":[10,10],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"k8s.io/client-go","file":"util/cert/cert.go","lines":[173,173],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"k8s.io/client-go","file":"util/cert/cert.go","lines":[206,206],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"k8s.io/client-go","file":"util/certificate/certificate_manager.go","lines":[777,777],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"k8s.io/client-go","file":"util/keyutil/key.go","lines":[46,46],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"google.golang.org/protobuf","file":"internal/cmd/generate-corpus/main.go","lines":[117,117],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"google.golang.org/protobuf","file":"internal/cmd/generate-corpus/main.go","lines":[125,125],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"google.golang.org/protobuf","file":"internal/cmd/generate-corpus/main.go","lines":[133,133],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/net","file":"websocket/hybi.go","lines":[391,391],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/net","file":"xsrftoken/xsrf.go","lines":[47,47],"algorithm":"HMAC","what":"mac","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"acme/acme.go","lines":[787,787],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"acme/autocert/autocert.go","lines":[636,636],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"acme/autocert/autocert.go","lines":[638,638],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"acme/autocert/autocert.go","lines":[940,940],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"acme/autocert/internal/acmetest/ca.go","lines":[94,94],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"acme/autocert/internal/acmetest/ca.go","lines":[556,556],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"acme/autocert/internal/acmetest/ca.go","lines":[562,562],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"acme/internal/acmeprobe/prober.go","lines":[107,107],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"acme/internal/acmeprobe/prober.go","lines":[424,424],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"curve25519/curve25519.go","lines":[40,40],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"curve25519/curve25519.go","lines":[79,79],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"curve25519/curve25519.go","lines":[83,87],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ed25519/ed25519.go","lines":[51,51],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ed25519/ed25519.go","lines":[59,59],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ed25519/ed25519.go","lines":[65,65],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ed25519/ed25519.go","lines":[71,71],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"nacl/box/box.go","lines":[71,71],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"nacl/box/box.go","lines":[92,92],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"nacl/sign/sign.go","lines":[31,31],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"nacl/sign/sign.go","lines":[44,44],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"nacl/sign/sign.go","lines":[61,61],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"otr/otr.go","lines":[897,897],"algorithm":"HMAC","what":"mac","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"otr/otr.go","lines":[1009,1009],"algorithm":"HMAC","what":"mac","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"otr/otr.go","lines":[1086,1086],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"otr/otr.go","lines":[1221,1221],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"otr/otr.go","lines":[1232,1232],"algorithm":"DSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"otr/otr.go","lines":[1242,1242],"algorithm":"DSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"otr/otr.go","lines":[1275,1275],"algorithm":"DSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"otr/otr.go","lines":[1278,1278],"algorithm":"DSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[613,613],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[680,680],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[776,776],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[923,923],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[1034,1034],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[1753,1753],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/kex.go","lines":[474,474],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/kex.go","lines":[507,507],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/kex.go","lines":[551,551],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/mlkem.go","lines":[65,65],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/mlkem.go","lines":[122,122],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/mldsa.go","lines":[340,340],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/mldsa.go","lines":[368,368],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/mldsa.go","lines":[454,454],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/mldsa.go","lines":[510,510],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/knownhosts/knownhosts.go","lines":[543,543],"algorithm":"HMAC","what":"mac","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/mac.go","lines":[79,79],"algorithm":"HMAC","what":"mac","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/mac.go","lines":[82,82],"algorithm":"HMAC","what":"mac","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"x509roots/nss/parser.go","lines":[99,99],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"}
]}
```