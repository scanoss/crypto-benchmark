I traced reachability by hand. There is no Go toolchain here, so I built an import closure from `app/cmd/prometheus`. I then followed callers function by function for each use the inventory flagged. The inventory marked many uses "unknown", and I resolved those from the source. A few "reachable" calls are static-path judgments rather than confirmed runtime paths.

**Reachable**
- **JWT signing (`golang-jwt/jwt/v5`).** `prometheus/common` config calls `ParseRSAPrivateKeyFromPEM` and signs with `SigningMethodRSA.Sign`. The Stackit key flow signs RS512 tokens the same way.
- **Google OAuth2 (`golang.org/x/oauth2`).** `jws.Encode` signs with RSA-PKCS1v15. `ParseKey` parses the RSA private key.
- **OCI SDK.** It signs requests with RSA-PSS or PKCS1v15, parses RSA private keys, and generates RSA session keys. The key generation is in the instance-principal path, which `discovery/oci` uses.
- **AWS SDK v2.** `LoadDefaultConfig` is called from `prometheus/sigv4`. That reaches the SHA-1 cache-path hash and the ECDSA DPoP sign and key parse.
- **`miekg/dns`.** The HMAC-SHA1 in TSIG is reached from the client `Exchange` path.
- **Gophercloud.** The EC2 and OAuth1 HMAC-SHA1 signers are reached from the `openstack` auth switch.
- **`x/crypto/pkcs12`.** It is reached via `azidentity`, and uses SHA-1 in its MAC and key derivation.
- **Other SHA-1 uses.** These are `azidentity`'s PKCS parse, MSAL Service Fabric, `go-ovh` and `youmark/pkcs8` PBKDF2.

**Unreachable**
- **`golang-jwt/jwt/v5`.** The ECDSA, Ed25519 and RSA-PSS methods are never called. Neither is RSA verify.
- **`miekg/dns`.** The DNSSEC and SIG(0) code is never called. This covers RSA, ECDSA and Ed25519 verify and key generation, plus the SHA-1 and MD5 hashing. NSEC3 hashing is also never called.
- **`x/crypto`.** `ssh`, `otr`, `acme`, `ocsp`, `curve25519`, `nacl`, `ed25519` and `x509roots` are not in the import closure. So the DSA, X25519, ECDH, Ed25519, SHA-1 and MD5 uses there are unreachable.
- **`aws-sdk-go` v1.** It is not imported.
- **Other unreachable uses:**
  - the AWS v4a ECDSA verify
  - the smithy MD5
  - Gophercloud RSA password decrypt
  - `resty` MD5
  - `uuid` MD5 and SHA-1
  - `go-zookeeper` SHA-1
  - `gorilla/websocket` SHA-1
  - the `client-go` key generation and parsing
  - the `prometheus/common` `generate.go` key generation
  - the Hetzner SSH key code
  - MSAL certificate thumbprint SHA-1
  - the Google `idtoken` and `auth` JWT verify

I didn't report every inventory finding. I left out `client-go` key parsing, Google `auth` `ParseKey`, the enterprise-certificate-proxy key parse and the `youmark/pkcs8` plain-parse branch. The reachability call was too uncertain, or the algorithm wasn't fixed by the call.

```json
{"claims": [
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa.go","lines":[88,88],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa_utils.go","lines":[27,28],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa.go","lines":[65,65],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa_pss.go","lines":[103,103],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa_pss.go","lines":[127,127],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ecdsa.go","lines":[83,83],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ecdsa.go","lines":[111,111],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ed25519.go","lines":[49,49],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/oauth2","file":"jws/jws.go","lines":[160,160],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"golang.org/x/oauth2","file":"internal/oauth2.go","lines":[25,27],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"golang.org/x/oauth2","file":"jws/jws.go","lines":[179,179],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/oracle/oci-go-sdk/v65","file":"common/http_signer.go","lines":[301,301],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/oracle/oci-go-sdk/v65","file":"common/http_signer.go","lines":[303,303],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/oracle/oci-go-sdk/v65","file":"common/helpers.go","lines":[259,262],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"github.com/oracle/oci-go-sdk/v65","file":"common/auth/federation_client.go","lines":[701,701],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/oracle/oci-go-sdk/v65","file":"common/auth/federation_client.go","lines":[961,961],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/oracle/oci-go-sdk/v65","file":"common/auth/federation_client.go","lines":[763,763],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/oracle/oci-go-sdk/v65","file":"common/auth/workload_identity_federation.go","lines":[178,178],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/oracle/oci-go-sdk/v65","file":"common/pkcs11auth/pkcs11.go","lines":[405,405],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/oracle/oci-go-sdk/v65","file":"objectstorage/transfer/multipart_manifest.go","lines":[149,149],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/stackitcloud/stackit-sdk-go/core","file":"clients/key_flow.go","lines":[375,375],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/stackitcloud/stackit-sdk-go/core","file":"clients/key_flow.go","lines":[274,274],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/credentials","file":"ssocreds/sso_cached_token.go","lines":[32,32],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/credentials","file":"logincreds/dpop.go","lines":[65,65],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/credentials","file":"logincreds/dpop.go","lines":[83,83],"algorithm":"ECDSA","what":"key","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/internal/v4a","file":"internal/crypto/ecc.go","lines":[70,70],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/aws/smithy-go","file":"transport/http/md5_checksum.go","lines":[13,13],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/miekg/dns","file":"tsig.go","lines":[46,46],"algorithm":"SHA-1","what":"mac","verdict":"reachable"},
{"component":"github.com/miekg/dns","file":"dnssec.go","lines":[441,441],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/miekg/dns","file":"dnssec.go","lines":[455,455],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/miekg/dns","file":"dnssec.go","lines":[466,466],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"github.com/miekg/dns","file":"dnssec.go","lines":[200,200],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/miekg/dns","file":"sig0.go","lines":[171,171],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/miekg/dns","file":"sig0.go","lines":[178,178],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/miekg/dns","file":"sig0.go","lines":[186,186],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"github.com/miekg/dns","file":"dnssec_keygen.go","lines":[47,47],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/miekg/dns","file":"dnssec_keygen.go","lines":[61,61],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/miekg/dns","file":"dnssec_keygen.go","lines":[68,68],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/miekg/dns","file":"dnssec_keyscan.go","lines":[140,140],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/miekg/dns","file":"nsecx.go","lines":[29,29],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/gophercloud/gophercloud/v2","file":"openstack/identity/v3/ec2tokens/requests.go","lines":[336,336],"algorithm":"SHA-1","what":"mac","verdict":"reachable"},
{"component":"github.com/gophercloud/gophercloud/v2","file":"openstack/identity/v3/oauth1/requests.go","lines":[567,567],"algorithm":"SHA-1","what":"mac","verdict":"reachable"},
{"component":"github.com/gophercloud/gophercloud/v2","file":"openstack/compute/v2/servers/results.go","lines":[124,124],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"github.com/gophercloud/gophercloud/v2","file":"openstack/objectstorage/v1/objects/requests.go","lines":[648,648],"algorithm":"SHA-1","what":"mac","verdict":"unreachable"},
{"component":"github.com/gophercloud/gophercloud/v2","file":"openstack/objectstorage/v1/objects/requests.go","lines":[241,241],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"pkcs12/mac.go","lines":[45,45],"algorithm":"SHA-1","what":"mac","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"pkcs12/pbkdf.go","lines":[19,19],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/AzureAD/microsoft-authentication-library-for-go","file":"apps/managedidentity/servicefabric.go","lines":[120,120],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/AzureAD/microsoft-authentication-library-for-go","file":"apps/internal/oauth/ops/accesstokens/accesstokens.go","lines":[161,161],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/Azure/azure-sdk-for-go/sdk/azidentity","file":"client_certificate_credential.go","lines":[119,121],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"github.com/ovh/go-ovh","file":"ovh/ovh.go","lines":[365,365],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/youmark/pkcs8","file":"kdf_pbkdf2.go","lines":[30,30],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/go-zookeeper/zk","file":"util.go","lines":[29,29],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/uuid","file":"hash.go","lines":[50,50],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/uuid","file":"hash.go","lines":[58,58],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/gorilla/websocket","file":"util.go","lines":[20,20],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/go-resty/resty/v2","file":"digest.go","lines":[32,34],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/prometheus/common","file":"config/generate.go","lines":[78,78],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/prometheus/common","file":"config/generate.go","lines":[120,120],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/hetznercloud/hcloud-go/v2","file":"hcloud/exp/kit/sshutil/ssh_key.go","lines":[17,17],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/hetznercloud/hcloud-go/v2","file":"hcloud/exp/kit/sshutil/ssh_key.go","lines":[89,89],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/docker/go-connections","file":"tlsconfig/fixtures/generate.go","lines":[64,64],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/docker/go-connections","file":"tlsconfig/fixtures/generate.go","lines":[68,68],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"k8s.io/client-go","file":"util/cert/cert.go","lines":[173,173],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"k8s.io/client-go","file":"util/keyutil/key.go","lines":[46,46],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/microsoft/go-winio","file":"pkg/guid/guid.go","lines":[68,68],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/stretchr/objx","file":"security.go","lines":[10,10],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go","file":"service/cloudfront/sign/policy.go","lines":[205,205],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go","file":"service/s3/body_hash.go","lines":[47,47],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth","file":"internal/jwt/jwt.go","lines":[195,195],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth","file":"internal/jwt/jwt.go","lines":[202,202],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[613,613],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[776,776],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[1034,1034],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/kex.go","lines":[474,474],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"curve25519/curve25519.go","lines":[79,79],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"nacl/box/box.go","lines":[92,92],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ed25519/ed25519.go","lines":[65,65],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"otr/otr.go","lines":[1242,1242],"algorithm":"DSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"otr/otr.go","lines":[1278,1278],"algorithm":"DSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ocsp/ocsp.go","lines":[172,172],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ocsp/ocsp.go","lines":[158,158],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"acme/autocert/autocert.go","lines":[636,636],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"acme/acme.go","lines":[787,787],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"}
]}
```