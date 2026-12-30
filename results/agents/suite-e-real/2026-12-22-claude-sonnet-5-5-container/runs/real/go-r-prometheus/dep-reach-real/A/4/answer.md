Nearly all of the cryptography in the dependencies belongs to the key- and credential-handling code of the cloud SDKs, and about half of it is reachable from `app/cmd/prometheus`. I found no DSA, ECDH or X25519 use, and no MD5 or SHA-1 call that the code doesn't make.

There is no Go toolchain in this environment, so I traced reachability by hand. I walked the import graph from `app/cmd/prometheus` and then read the callers of each use. Interface calls were treated conservatively. For example, jwt's `SignedString` was counted as reaching every signing method, because all of them are registered at init.

Judgement calls you may want to check:
- **Stackit key flow:** I marked it reachable because the app calls `auth.SetupAuth`, which validates the key flow. `jwt.ParseRSAPrivateKeyFromPEM` and `x509.MarshalPKCS1PrivateKey` therefore count, as does RS512 signing.
- **Gophercloud HMAC-SHA1:** I marked the `ec2tokens` and `oauth1` calls reachable because `openstack.AuthenticatedClient` refers to them. They only run if the app is configured with those auth options.
- **Bare function references:** the `md5.New` entries in `go-resty` and the `sha1.New` entry in `youmark/pkcs8` are function references, not direct calls. I counted them as uses.
- **Out of scope:** I left out generic TLS and certificate-parse calls such as `tls.Dial` and `x509.ParseCertificate`, which don't name one of the algorithms you asked about. I also left out tests, examples and the SSH-agent wire marshalling.
- **Coverage:** the unreachable list is not exhaustive. I listed the unreachable uses I judged most significant, not every one in the dependency tree.

**Reachable (from the code I traced):**
- **miekg/dns:** HMAC-SHA1 for TSIG, reached through `Client.Exchange`.
- **oci-go-sdk:**
  - RSA private-key parsing for API-key auth.
  - RSA PKCS#1 v1.5 and PSS request signing.
  - RSA session-key generation for instance-principal auth.
- **MSAL and azidentity:**
  - RSA private-key parsing for client certificates, reached because the app calls `azidentity.ParseCertificates`.
  - SHA-1 certificate thumbprints.
- **golang-jwt:**
  - RSA, RSA-PSS, ECDSA and Ed25519 signing.
  - RSA private-key parsing for Stackit.
- **x/crypto/pkcs12:** SHA-1 HMAC and key derivation, plus key marshalling, reached through `ToPEM`.
- **youmark/pkcs8:** PKCS#8 parsing and the SHA-1 PBKDF2 hash.
- **AWS SDK v2:** SHA-1 cache-file name, ECDSA DPoP signing, and sigv4a P-256 (curve setup, key derivation and signing).
- **Google:** RSA service-account signing and private-key parsing.
- **Others:** OVH SHA-1 request signature, gophercloud HMAC-SHA1, and Stackit RSA key marshalling.

**Unreachable:**
- Verify paths in dns, jwt, oauth2 and Google auth.
- DNSSEC key generation.
- hcloud `sshutil`.
- OCI workload-identity, PKCS#11 and token-exchange code.
- uuid `NewMD5` and `NewSHA1`.
- zk `DigestACL`.
- websocket accept key.
- smithy MD5.
- k8s client-go key and certificate helpers.
- AWS SDK v1.
- Remaining code in unreachable packages.

```json
{"claims": [
{"component":"github.com/miekg/dns","file":"tsig.go","lines":[46,46],"algorithm":"HMAC","what":"mac","verdict":"reachable"},
{"component":"github.com/miekg/dns","file":"dnssec.go","lines":[441,441],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/miekg/dns","file":"dnssec.go","lines":[455,455],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/miekg/dns","file":"dnssec.go","lines":[466,466],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"github.com/miekg/dns","file":"sig0.go","lines":[171,171],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/miekg/dns","file":"sig0.go","lines":[178,178],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/miekg/dns","file":"sig0.go","lines":[186,186],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"github.com/miekg/dns","file":"dnssec_keygen.go","lines":[47,47],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/miekg/dns","file":"dnssec_keygen.go","lines":[61,61],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/miekg/dns","file":"dnssec_keygen.go","lines":[68,68],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/miekg/dns","file":"dnssec_keyscan.go","lines":[140,140],"algorithm":"Ed25519","what":"key","verdict":"unreachable"},
{"component":"github.com/miekg/dns","file":"nsecx.go","lines":[29,29],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/oracle/oci-go-sdk/v65","file":"common/helpers.go","lines":[259,259],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"github.com/oracle/oci-go-sdk/v65","file":"common/helpers.go","lines":[262,262],"algorithm":"unknown","what":"key","verdict":"reachable"},
{"component":"github.com/oracle/oci-go-sdk/v65","file":"common/http_signer.go","lines":[301,301],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/oracle/oci-go-sdk/v65","file":"common/http_signer.go","lines":[303,303],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/oracle/oci-go-sdk/v65","file":"common/auth/federation_client.go","lines":[701,701],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/oracle/oci-go-sdk/v65","file":"common/auth/federation_client.go","lines":[707,707],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"github.com/oracle/oci-go-sdk/v65","file":"common/auth/federation_client.go","lines":[644,644],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"github.com/oracle/oci-go-sdk/v65","file":"common/auth/federation_client.go","lines":[665,665],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"github.com/oracle/oci-go-sdk/v65","file":"common/auth/federation_client.go","lines":[763,763],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/oracle/oci-go-sdk/v65","file":"common/auth/federation_client.go","lines":[768,768],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"github.com/oracle/oci-go-sdk/v65","file":"common/auth/federation_client.go","lines":[961,961],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/oracle/oci-go-sdk/v65","file":"common/auth/utils.go","lines":[109,109],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"github.com/oracle/oci-go-sdk/v65","file":"common/auth/workload_identity_federation.go","lines":[173,173],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"github.com/oracle/oci-go-sdk/v65","file":"common/auth/workload_identity_federation.go","lines":[178,178],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/oracle/oci-go-sdk/v65","file":"common/pkcs11auth/pkcs11.go","lines":[405,405],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/oracle/oci-go-sdk/v65","file":"objectstorage/transfer/multipart_manifest.go","lines":[149,149],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/AzureAD/microsoft-authentication-library-for-go","file":"apps/managedidentity/servicefabric.go","lines":[120,120],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/AzureAD/microsoft-authentication-library-for-go","file":"apps/internal/oauth/ops/accesstokens/accesstokens.go","lines":[161,161],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/AzureAD/microsoft-authentication-library-for-go","file":"apps/confidential/confidential.go","lines":[118,118],"algorithm":"unknown","what":"key","verdict":"unreachable"},
{"component":"github.com/AzureAD/microsoft-authentication-library-for-go","file":"apps/confidential/confidential.go","lines":[127,127],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"github.com/Azure/azure-sdk-for-go/sdk/azidentity","file":"client_certificate_credential.go","lines":[119,119],"algorithm":"unknown","what":"key","verdict":"reachable"},
{"component":"github.com/Azure/azure-sdk-for-go/sdk/azidentity","file":"client_certificate_credential.go","lines":[121,121],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"github.com/Azure/azure-sdk-for-go/sdk/azidentity","file":"client_certificate_credential.go","lines":[130,130],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa_utils.go","lines":[27,27],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa_utils.go","lines":[28,28],"algorithm":"unknown","what":"key","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa.go","lines":[88,88],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa_pss.go","lines":[127,127],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ecdsa.go","lines":[111,111],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ed25519.go","lines":[73,73],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa.go","lines":[65,65],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa_pss.go","lines":[103,103],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ecdsa.go","lines":[83,83],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ed25519.go","lines":[49,49],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa_utils.go","lines":[63,64],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa_utils.go","lines":[90,94],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ecdsa_utils.go","lines":[27,28],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ecdsa_utils.go","lines":[54,54],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ed25519_utils.go","lines":[28,28],"algorithm":"Ed25519","what":"key","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ed25519_utils.go","lines":[53,53],"algorithm":"Ed25519","what":"key","verdict":"unreachable"},
{"component":"github.com/stackitcloud/stackit-sdk-go/core","file":"clients/key_flow.go","lines":[274,274],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"github.com/youmark/pkcs8","file":"pkcs8.go","lines":[139,139],"algorithm":"unknown","what":"key","verdict":"reachable"},
{"component":"github.com/youmark/pkcs8","file":"pkcs8.go","lines":[180,180],"algorithm":"unknown","what":"key","verdict":"reachable"},
{"component":"github.com/youmark/pkcs8","file":"kdf_pbkdf2.go","lines":[30,30],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/youmark/pkcs8","file":"pkcs8.go","lines":[191,191],"algorithm":"unknown","what":"key","verdict":"unreachable"},
{"component":"github.com/youmark/pkcs8","file":"pkcs8.go","lines":[199,199],"algorithm":"unknown","what":"key","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"pkcs12/mac.go","lines":[45,45],"algorithm":"HMAC","what":"mac","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"pkcs12/pbkdf.go","lines":[19,19],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"pkcs12/safebags.go","lines":[41,41],"algorithm":"unknown","what":"key","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"pkcs12/pkcs12.go","lines":[176,176],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"pkcs12/pkcs12.go","lines":[178,178],"algorithm":"ECDSA","what":"key","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/credentials","file":"ssocreds/sso_cached_token.go","lines":[32,32],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/credentials","file":"logincreds/dpop.go","lines":[65,65],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/credentials","file":"logincreds/dpop.go","lines":[83,83],"algorithm":"ECDSA","what":"key","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/internal/v4a","file":"v4a.go","lines":[60,60],"algorithm":"ECDSA","what":"key","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/internal/v4a","file":"v4a.go","lines":[146,146],"algorithm":"ECDSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/internal/v4a","file":"v4a.go","lines":[480,480],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/internal/v4a","file":"internal/crypto/ecc.go","lines":[70,70],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/aws/smithy-go","file":"transport/http/md5_checksum.go","lines":[13,13],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/ovh/go-ovh","file":"ovh/ovh.go","lines":[365,365],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/gophercloud/gophercloud/v2","file":"openstack/identity/v3/ec2tokens/requests.go","lines":[336,336],"algorithm":"HMAC","what":"mac","verdict":"reachable"},
{"component":"github.com/gophercloud/gophercloud/v2","file":"openstack/identity/v3/oauth1/requests.go","lines":[567,567],"algorithm":"HMAC","what":"mac","verdict":"reachable"},
{"component":"github.com/gophercloud/gophercloud/v2","file":"openstack/compute/v2/servers/results.go","lines":[124,124],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"github.com/gophercloud/gophercloud/v2","file":"openstack/objectstorage/v1/objects/requests.go","lines":[241,241],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/oauth2","file":"jws/jws.go","lines":[160,160],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"golang.org/x/oauth2","file":"jws/jws.go","lines":[179,179],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/oauth2","file":"internal/oauth2.go","lines":[25,25],"algorithm":"unknown","what":"key","verdict":"reachable"},
{"component":"golang.org/x/oauth2","file":"internal/oauth2.go","lines":[27,27],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"cloud.google.com/go/auth","file":"internal/internal.go","lines":[90,92],"algorithm":"unknown","what":"key","verdict":"reachable"},
{"component":"cloud.google.com/go/auth","file":"internal/jwt/jwt.go","lines":[195,195],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth","file":"internal/jwt/jwt.go","lines":[202,202],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth","file":"credentials/idtoken/validate.go","lines":[207,207],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth","file":"credentials/idtoken/validate.go","lines":[242,242],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"google.golang.org/api","file":"idtoken/validate.go","lines":[206,206],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"google.golang.org/api","file":"idtoken/validate.go","lines":[242,242],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/hetznercloud/hcloud-go/v2","file":"hcloud/exp/kit/sshutil/ssh_key.go","lines":[17,17],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/hetznercloud/hcloud-go/v2","file":"hcloud/exp/kit/sshutil/ssh_key.go","lines":[89,89],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/uuid","file":"hash.go","lines":[50,50],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/uuid","file":"hash.go","lines":[58,58],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/go-zookeeper/zk","file":"util.go","lines":[29,29],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/gorilla/websocket","file":"util.go","lines":[20,20],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/go-resty/resty/v2","file":"digest.go","lines":[32,34],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/prometheus/alertmanager","file":"config/coordinator.go","lines":[181,181],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/googleapis/enterprise-certificate-proxy","file":"internal/signer/linux/pkcs11/pkcs11.go","lines":[241,241],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"github.com/googleapis/enterprise-certificate-proxy","file":"internal/signer/linux/pkcs11/pkcs11.go","lines":[254,254],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"k8s.io/client-go","file":"util/keyutil/key.go","lines":[46,46],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"k8s.io/client-go","file":"util/keyutil/key.go","lines":[176,176],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"k8s.io/client-go","file":"util/keyutil/key.go","lines":[310,310],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"k8s.io/client-go","file":"util/cert/cert.go","lines":[173,173],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"k8s.io/client-go","file":"util/cert/cert.go","lines":[206,206],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go","file":"aws/credentials/ssocreds/sso_cached_token.go","lines":[31,31],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go","file":"aws/credentials/ssocreds/provider.go","lines":[149,149],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go","file":"private/checksum/content_md5.go","lines":[43,43],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go","file":"service/s3/sse.go","lines":[80,80],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go","file":"service/sqs/checksums.go","lines":[102,102],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go","file":"service/cloudfront/sign/policy.go","lines":[205,205],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go","file":"service/cloudfront/sign/policy.go","lines":[200,200],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"}
]}
```