I couldn't build a call graph, because there is no Go toolchain here. I did this by hand in two steps. First I built an import graph from `app/cmd/prometheus` over the dependency sources. Then I traced each crypto call to its callers. Treat "unreachable" as "I found no caller on a path from the entry point", not as proof.

**Reachable**
- **Entry point:** `plugins` pulls in all the service-discovery packages. That links Azure, AWS v2, OCI, Google/GCE, OVH, Stackit, OpenStack and Nomad/Consul, plus `prometheus/common/config`.
- **golang-jwt:** the RSA signing in `rsa.go:88` and `rsa_pss.go:127` is reachable. Callers are the MSAL client-assertion code, `prometheus/common` OAuth assertion and the Stackit key flow. `rsa_utils.go:27-28` (RSA private-key parse) is reachable the same way. Every jwt verify path is unreachable, because callers only use `ParseUnverified`.
- **MSAL:** SHA-1 thumbprints in `accesstokens.go:161` and `servicefabric.go:120`. Azure discovery calls `NewDefaultAzureCredential` and `NewManagedIdentityCredential`.
- **azidentity:** RSA PKCS#1 key parse in `client_certificate_credential.go:121` and `:130`, reached through `ParseCertificates` in the environment credential.
- **Stackit:** RSA key serialization in `key_flow.go:274`. I assumed the Stackit discovery calls `auth.SetupAuth` (so the key flow is reached) but did not confirm it.
- **OCI:**
  - RSA signing in `http_signer.go:301` and `:303`.
  - RSA key generation for the instance-principal session key in `federation_client.go:701`.
  - RSA key parse in `helpers.go:259` and `:262`.
- **AWS v2:**
  - SHA-1 in `ssocreds/sso_cached_token.go:32`.
  - ECDSA signing in `logincreds/dpop.go:65`.
  - The P-256 curve set up at package init in `v4a/v4a.go:60`.
- **oauth2:** RSA signing in `jws/jws.go:160`, reached from the service-account JWT token source.
- **OVH:** SHA-1 request signature in `ovh.go:365`.
- **x/crypto pkcs12:** SHA-1 in `pbkdf.go:19` and HMAC-SHA1 in `mac.go:45`, reached from azidentity's PKCS#12 decoding.

**Unreachable**
- **Not linked at all:**
  - The `x/crypto` packages `ssh`, `acme`, `otr`, `nacl` and `ocsp`.
  - `x/net/websocket`.
  - The Google `idtoken` packages.
  - AWS SDK v1 SSO, S3, SQS and CloudFront.
  - `alertmanager/config`.
  - The OCI `pkcs11` and multipart packages.
  - The ECP pkcs11 signer.
  - The `gophercloud` objects package.
  - The `hcloud` `sshutil` package.
  - The `docker/go-connections` fixtures.
  - The `go:build ignore` generator `prometheus/common/config/generate.go`.
- **Linked but no caller:**
  - All of `miekg/dns` DNSSEC, SIG(0) and NSEC3.
  - `uuid.NewMD5` and `NewSHA1`.
  - zk `DigestACL`.
  - The gorilla `computeAcceptKey`, used only by the Nomad exec websocket.
  - The `gophercloud` `decryptPassword`.
  - The k8s `util/cert`, `keyutil` and `certificate` generators.
  - OAuth2 `jws.Verify`.
  - `cloud.google.com/go/auth` `internal/jwt` verify.
  - AWS `v4a` `VerifySignature`.
  - The `smithy-go` MD5 content-checksum middleware.
  - OCI workload-identity MD5 and the cacheable and workload key generators.
  - `confidential.CertFromPEM`.

I left out plain `x509` calls that don't fix an algorithm, such as `ParseCertificate`, `NewCertPool` and `ParsePKCS8PrivateKey`. I did not list every unreachable `x/crypto` and AWS v1 line, only the main ones.

```json
{"claims": [
{"component":"github.com/AzureAD/microsoft-authentication-library-for-go","file":"apps/managedidentity/servicefabric.go","lines":[120,120],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/AzureAD/microsoft-authentication-library-for-go","file":"apps/internal/oauth/ops/accesstokens/accesstokens.go","lines":[161,161],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/AzureAD/microsoft-authentication-library-for-go","file":"apps/confidential/confidential.go","lines":[127,127],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"github.com/Azure/azure-sdk-for-go/sdk/azidentity","file":"client_certificate_credential.go","lines":[121,121],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"github.com/Azure/azure-sdk-for-go/sdk/azidentity","file":"client_certificate_credential.go","lines":[130,130],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa.go","lines":[88,88],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa_pss.go","lines":[127,127],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa_utils.go","lines":[27,28],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa.go","lines":[65,65],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa_pss.go","lines":[103,103],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ecdsa.go","lines":[83,83],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ecdsa.go","lines":[111,111],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ed25519.go","lines":[49,49],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"github.com/stackitcloud/stackit-sdk-go/core","file":"clients/key_flow.go","lines":[274,274],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"github.com/oracle/oci-go-sdk/v65","file":"common/http_signer.go","lines":[301,301],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/oracle/oci-go-sdk/v65","file":"common/http_signer.go","lines":[303,303],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/oracle/oci-go-sdk/v65","file":"common/auth/federation_client.go","lines":[701,701],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/oracle/oci-go-sdk/v65","file":"common/helpers.go","lines":[259,259],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"github.com/oracle/oci-go-sdk/v65","file":"common/helpers.go","lines":[262,262],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"github.com/oracle/oci-go-sdk/v65","file":"common/auth/federation_client.go","lines":[763,763],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/oracle/oci-go-sdk/v65","file":"common/auth/federation_client.go","lines":[961,961],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/oracle/oci-go-sdk/v65","file":"common/auth/workload_identity_federation.go","lines":[178,178],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/oracle/oci-go-sdk/v65","file":"common/pkcs11auth/pkcs11.go","lines":[405,405],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/oracle/oci-go-sdk/v65","file":"objectstorage/transfer/multipart_manifest.go","lines":[149,149],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2/credentials","file":"ssocreds/sso_cached_token.go","lines":[32,32],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/credentials","file":"logincreds/dpop.go","lines":[65,65],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/internal/v4a","file":"v4a.go","lines":[60,60],"algorithm":"ECDSA","what":"other","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/internal/v4a","file":"internal/crypto/ecc.go","lines":[70,70],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/aws/smithy-go","file":"transport/http/md5_checksum.go","lines":[13,13],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/oauth2","file":"jws/jws.go","lines":[160,160],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"golang.org/x/oauth2","file":"jws/jws.go","lines":[179,179],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/ovh/go-ovh","file":"ovh/ovh.go","lines":[365,365],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"pkcs12/pbkdf.go","lines":[19,19],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"pkcs12/mac.go","lines":[45,45],"algorithm":"SHA-1","what":"mac","verdict":"reachable"},
{"component":"github.com/google/uuid","file":"hash.go","lines":[50,50],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/uuid","file":"hash.go","lines":[58,58],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/go-zookeeper/zk","file":"util.go","lines":[29,29],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/gorilla/websocket","file":"util.go","lines":[20,20],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/hetznercloud/hcloud-go/v2","file":"hcloud/exp/kit/sshutil/ssh_key.go","lines":[17,17],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/miekg/dns","file":"dnssec.go","lines":[441,441],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/miekg/dns","file":"dnssec.go","lines":[455,455],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/miekg/dns","file":"dnssec.go","lines":[466,466],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"github.com/miekg/dns","file":"dnssec_keyscan.go","lines":[140,140],"algorithm":"Ed25519","what":"key","verdict":"unreachable"},
{"component":"github.com/miekg/dns","file":"dnssec_keygen.go","lines":[47,47],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/miekg/dns","file":"dnssec_keygen.go","lines":[61,61],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/miekg/dns","file":"dnssec_keygen.go","lines":[68,68],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/miekg/dns","file":"nsecx.go","lines":[29,29],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/miekg/dns","file":"sig0.go","lines":[171,171],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/miekg/dns","file":"sig0.go","lines":[178,178],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/miekg/dns","file":"sig0.go","lines":[186,186],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"github.com/gophercloud/gophercloud/v2","file":"openstack/compute/v2/servers/results.go","lines":[124,124],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"github.com/gophercloud/gophercloud/v2","file":"openstack/objectstorage/v1/objects/requests.go","lines":[241,241],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"k8s.io/client-go","file":"util/cert/cert.go","lines":[173,173],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"k8s.io/client-go","file":"util/cert/cert.go","lines":[206,206],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"k8s.io/client-go","file":"util/keyutil/key.go","lines":[46,46],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"k8s.io/client-go","file":"util/certificate/certificate_manager.go","lines":[777,777],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/prometheus/common","file":"config/generate.go","lines":[78,78],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/prometheus/common","file":"config/generate.go","lines":[120,120],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/prometheus/alertmanager","file":"config/coordinator.go","lines":[181,181],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth","file":"internal/jwt/jwt.go","lines":[195,195],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth","file":"internal/jwt/jwt.go","lines":[202,202],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth","file":"credentials/idtoken/validate.go","lines":[207,207],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth","file":"credentials/idtoken/validate.go","lines":[242,242],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"google.golang.org/api","file":"idtoken/validate.go","lines":[206,206],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"google.golang.org/api","file":"idtoken/validate.go","lines":[242,242],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/googleapis/enterprise-certificate-proxy","file":"internal/signer/linux/pkcs11/pkcs11.go","lines":[241,241],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/kex.go","lines":[226,226],"algorithm":"ECDH","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/kex.go","lines":[507,507],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[613,613],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[776,776],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[1034,1034],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[1753,1753],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"acme/autocert/autocert.go","lines":[636,636],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"acme/acme.go","lines":[787,787],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"otr/otr.go","lines":[1242,1242],"algorithm":"DSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"nacl/box/box.go","lines":[92,92],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/net","file":"websocket/hybi.go","lines":[391,391],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go","file":"aws/credentials/ssocreds/sso_cached_token.go","lines":[31,31],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go","file":"service/cloudfront/sign/policy.go","lines":[205,205],"algorithm":"RSA","what":"signature","verdict":"unreachable"}
]}
```