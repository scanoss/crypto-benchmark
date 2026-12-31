Almost all the RSA, DSA, elliptic-curve, MD5 and SHA-1 calls in the dependencies are never reached from `app/cmd/prometheus`. The reached ones are in the Azure, AWS, OCI, STACKIT, OVH, OpenStack, `miekg/dns`, `x/oauth2` and `golang-jwt` code.

I had no Go toolchain, so I did not build a call graph. I traced reachability by hand from the application's imports and call sites. Treat these verdicts as source-traced judgements, not tool-proven ones.

**Reachable**
- **`x/crypto/pkcs12` (SHA-1):** the MAC check and key derivation run when azidentity's `ParseCertificates` is called. `NewDefaultAzureCredential` leads to it.
- **MSAL and azidentity (SHA-1, RSA):** the app calls `azidentity.NewClientCertificateCredential`. MSAL then computes a SHA-1 certificate thumbprint. It also signs the client assertion with `jwt` RS256 or PS256, at `rsa.go:88` and `rsa_pss.go:127`. The Service Fabric thumbprint is also SHA-1.
- **`golang-jwt` key parsing (RSA):** `prometheus/common` `oauth_assertion.go` and STACKIT `key_flow.go` call `ParseRSAPrivateKeyFromPEM`, which is `rsa_utils.go:27-28`. STACKIT then signs with RS512.
- **AWS v2 (SHA-1):** the app calls `LoadDefaultConfig`. The config package pulls in `ssocreds`, which hashes with SHA-1 in `StandardCachedTokenFilepath`.
- **`miekg/dns` (HMAC-SHA1):** TSIG generation is reached from the DNS client's exchange path. This relies on the static path being present, not on the app setting a TSIG secret.
- **OCI SDK (RSA, SHA-1):** the HTTP request signer uses RSA (PSS or PKCS#1 v1.5). PKCS#8 key parsing goes through `youmark/pkcs8`, which allows SHA-1 as the PBKDF2 PRF.
- **OVH (SHA-1):** request signing hashes with SHA-1.
- **`x/oauth2` jws (RSA):** it signs with RSA PKCS#1 v1.5.
- **gophercloud (HMAC-SHA1):** `openstack/client.go` calls `ec2tokens.Create` and `oauth1.Create`, which sign with HMAC-SHA1. Reachability here is static only: the calls sit in a `switch` on the auth-options type.

**Unreachable**
- **`x/crypto` otherwise:** the only packages the app uses are `pkcs12`, via azidentity, and `ssh`, via hcloud's `sshutil`. The other `x/crypto` hits are in `ssh`, `otr`, `ocsp`, `ed25519`, `nacl`, `curve25519`, `acme` and the `ssh` agent. That includes every DSA, X25519 and ECDH use. Nothing the app uses imports them, and the `ssh` and `acme` hits are in packages the app never reaches.
- **`golang-jwt` otherwise:** the verify paths, the ECDSA paths and Ed25519.
- **Verify, keygen and SHA-1/MD5 helpers:** `miekg/dns` (DNSSEC, SIG(0), key generation, NSEC3 hashing), `google/uuid` v3/v5, resty digest, zookeeper, `go-winio`, `objx`, `alertmanager/config`, the AWS v1 SDK, the OCI sub-packages and the `x/oauth2` verify.
- **Other:** gorilla/websocket (only nomad's alloc-exec uses it), cloud `auth`/`api` idtoken, enterprise-certificate-proxy's PKCS#11 signer, k8s client-go cert helpers, the STACKIT/aws `v4a` ECDSA verify, and the aws `logincreds` DPoP ECDSA sign.

Some claims are below, and a few reachable-verdict calls are less certain than the rest. In `golang-jwt`, I treated the ECDSA and Ed25519 methods as unreachable even though `SignedString` dispatches through an interface. I included some scanner-only lines in `x/crypto` without reading each one.

```json
{"claims": [
{"component":"golang.org/x/crypto","file":"pkcs12/mac.go","lines":[45,45],"algorithm":"SHA-1","what":"mac","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"pkcs12/pbkdf.go","lines":[19,19],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/AzureAD/microsoft-authentication-library-for-go","file":"apps/internal/oauth/ops/accesstokens/accesstokens.go","lines":[161,161],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/AzureAD/microsoft-authentication-library-for-go","file":"apps/managedidentity/servicefabric.go","lines":[120,120],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa.go","lines":[88,88],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa_pss.go","lines":[127,127],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa_utils.go","lines":[27,28],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa.go","lines":[65,65],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa_pss.go","lines":[103,103],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ecdsa.go","lines":[83,83],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ecdsa.go","lines":[111,111],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ed25519.go","lines":[49,49],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"github.com/stackitcloud/stackit-sdk-go/core","file":"clients/key_flow.go","lines":[375,375],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/credentials","file":"ssocreds/sso_cached_token.go","lines":[32,32],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/credentials","file":"logincreds/dpop.go","lines":[65,65],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2/internal/v4a","file":"internal/crypto/ecc.go","lines":[70,70],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/ovh/go-ovh","file":"ovh/ovh.go","lines":[365,365],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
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
{"component":"github.com/oracle/oci-go-sdk/v65","file":"common/http_signer.go","lines":[301,301],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/oracle/oci-go-sdk/v65","file":"common/http_signer.go","lines":[303,303],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/oracle/oci-go-sdk/v65","file":"common/helpers.go","lines":[238,238],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"github.com/youmark/pkcs8","file":"kdf_pbkdf2.go","lines":[30,30],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"golang.org/x/oauth2","file":"jws/jws.go","lines":[160,160],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"golang.org/x/oauth2","file":"jws/jws.go","lines":[179,179],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/gophercloud/gophercloud/v2","file":"openstack/identity/v3/ec2tokens/requests.go","lines":[336,336],"algorithm":"HMAC","what":"mac","verdict":"reachable"},
{"component":"github.com/gophercloud/gophercloud/v2","file":"openstack/identity/v3/oauth1/requests.go","lines":[567,567],"algorithm":"HMAC","what":"mac","verdict":"reachable"},
{"component":"github.com/gophercloud/gophercloud/v2","file":"openstack/objectstorage/v1/objects/requests.go","lines":[648,648],"algorithm":"HMAC","what":"mac","verdict":"unreachable"},
{"component":"github.com/gophercloud/gophercloud/v2","file":"openstack/objectstorage/v1/objects/requests.go","lines":[241,241],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/gophercloud/gophercloud/v2","file":"openstack/compute/v2/servers/results.go","lines":[124,124],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"github.com/gorilla/websocket","file":"util.go","lines":[20,20],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/uuid","file":"hash.go","lines":[50,50],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/uuid","file":"hash.go","lines":[58,58],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/aws/smithy-go","file":"transport/http/md5_checksum.go","lines":[13,13],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/prometheus/alertmanager","file":"config/coordinator.go","lines":[181,181],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/go-zookeeper/zk","file":"util.go","lines":[29,29],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/hetznercloud/hcloud-go/v2","file":"hcloud/exp/kit/sshutil/ssh_key.go","lines":[17,17],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/hetznercloud/hcloud-go/v2","file":"hcloud/exp/kit/sshutil/ssh_key.go","lines":[89,89],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go","file":"service/cloudfront/sign/policy.go","lines":[205,205],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go","file":"aws/credentials/ssocreds/sso_cached_token.go","lines":[31,31],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/googleapis/enterprise-certificate-proxy","file":"internal/signer/linux/pkcs11/pkcs11.go","lines":[254,254],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth","file":"credentials/idtoken/validate.go","lines":[207,207],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth","file":"credentials/idtoken/validate.go","lines":[242,242],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"google.golang.org/api","file":"idtoken/validate.go","lines":[206,206],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"google.golang.org/api","file":"idtoken/validate.go","lines":[242,242],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[613,613],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[776,776],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[680,680],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/kex.go","lines":[474,474],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ocsp/ocsp.go","lines":[172,172],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"otr/otr.go","lines":[1242,1242],"algorithm":"DSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"otr/otr.go","lines":[1278,1278],"algorithm":"DSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ed25519/ed25519.go","lines":[65,65],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"acme/autocert/autocert.go","lines":[636,636],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"}
]}
```