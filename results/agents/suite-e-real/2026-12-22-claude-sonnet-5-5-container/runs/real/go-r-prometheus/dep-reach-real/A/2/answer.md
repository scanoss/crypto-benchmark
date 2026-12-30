I read the code and traced reachability by hand, because no Go toolchain was available. It is a static, package-level approximation, not a full call graph. My import walk starts at `app/cmd/prometheus`. I then read the callers of each function that holds a use.

**Reachable**
- **AWS SDK v2 SSO credentials:** `StandardCachedTokenFilepath` hashes the SSO session key with SHA-1 (`sso_cached_token.go:32`). `config` and `ssocreds` call it.
- **AWS SDK v2 login credentials:** `mkdpop` signs a DPoP proof with ECDSA (`logincreds/dpop.go:65`). The login round-tripper calls it.
- **golang-jwt:** the RSA PKCS#1 v1.5 signing (`rsa.go:88`) and RSA-PSS signing (`rsa_pss.go:127`) are reached from `prometheus/common` config and from the MSAL client assertion.
- **MSAL:** the SHA-1 certificate thumbprint for the RS256 assertion (`accesstokens.go:161`). `azidentity.NewDefaultAzureCredential` reaches it through the client-certificate credential.
- **azidentity client certificate:** the private-key parse at `client_certificate_credential.go:119-130` (RSA/EC, PKCS#8 and PKCS#1). MSAL `confidential.go:118-127` does the same parse.
- **x/crypto pkcs12:** the SHA-1 key derivation (`pbkdf.go:19`), reached through `DecodeChain` in the client-certificate credential.
- **x/oauth2:** the RSA signing in `jws.go:160` and the RSA key parse in `internal/oauth2.go:25-27`. Both are reached through `google/jwt.go` and `jwt/jwt.go`.
- **OCI SDK:** RSA key generation for the instance-principal session key (`federation_client.go:701`), and the request signing with RSA-PSS or PKCS#1 v1.5 (`http_signer.go:301,303`). The OCI discovery code uses the instance-principal and raw-config providers.

**Unreachable**
- **miekg/dns DNSSEC, SIG(0) and NSEC3:** Prometheus only uses the DNS client exchange.
- **zk `DigestACL`:** the application only calls `zk.Connect`.
- **google/uuid:** nothing calls `NewMD5` or `NewSHA1`.
- **gorilla/websocket accept-key SHA-1:** only the Nomad exec websocket path calls it, and Prometheus never uses that path.
- **MSAL Service Fabric SHA-1:** only used for Service Fabric managed identity.
- **OCI SDK:**
  - The cacheable session-key RSA generation, the workload-identity 3072-bit key, and the workload-identity MD5 fingerprint.
  - These belong to flows the discovery code doesn't use.
- **AWS v4a:** the ECDSA verify helper.
- **smithy-go MD5:** the content-MD5 middleware is only added by S3 clients.
- **gophercloud:** the RSA password decrypt.
- **Google idtoken-style JWS verify:** `auth/internal/jwt` verify code (RSA PKCS#1 v1.5 and ECDSA).
- **x/oauth2:** `jws.Verify` (RSA).
- **k8s client-go:** the RSA/ECDSA key generation in `util/cert` and `util/keyutil`.
- **golang-jwt:** the other verify and ECDSA code. Nothing in the reachable code calls it.

I did not list every key parse and curve constant in these unreachable packages. The `x/crypto` ssh, acme, otr, nacl and curve25519 packages aren't imported at all. The same goes for the AWS SDK v1 S3, SQS and CloudFront packages and the enterprise-certificate-proxy signers.

```json
{"claims": [
{"component":"github.com/aws/aws-sdk-go-v2/credentials","file":"ssocreds/sso_cached_token.go","lines":[32,32],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/credentials","file":"logincreds/dpop.go","lines":[65,65],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa.go","lines":[88,88],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa_pss.go","lines":[127,127],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/AzureAD/microsoft-authentication-library-for-go","file":"apps/internal/oauth/ops/accesstokens/accesstokens.go","lines":[161,161],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/AzureAD/microsoft-authentication-library-for-go","file":"apps/confidential/confidential.go","lines":[118,127],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"github.com/Azure/azure-sdk-for-go/sdk/azidentity","file":"client_certificate_credential.go","lines":[119,130],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"pkcs12/pbkdf.go","lines":[19,19],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"golang.org/x/oauth2","file":"jws/jws.go","lines":[160,160],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"golang.org/x/oauth2","file":"internal/oauth2.go","lines":[25,27],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"github.com/oracle/oci-go-sdk/v65","file":"common/auth/federation_client.go","lines":[701,701],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/oracle/oci-go-sdk/v65","file":"common/http_signer.go","lines":[301,301],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/oracle/oci-go-sdk/v65","file":"common/http_signer.go","lines":[303,303],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/oracle/oci-go-sdk/v65","file":"common/auth/federation_client.go","lines":[763,763],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/oracle/oci-go-sdk/v65","file":"common/auth/federation_client.go","lines":[961,961],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/oracle/oci-go-sdk/v65","file":"common/auth/workload_identity_federation.go","lines":[178,178],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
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
{"component":"github.com/go-zookeeper/zk","file":"util.go","lines":[29,29],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/uuid","file":"hash.go","lines":[50,50],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/uuid","file":"hash.go","lines":[58,58],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/gorilla/websocket","file":"util.go","lines":[20,20],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/AzureAD/microsoft-authentication-library-for-go","file":"apps/managedidentity/servicefabric.go","lines":[120,120],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2/internal/v4a","file":"internal/crypto/ecc.go","lines":[70,70],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/aws/smithy-go","file":"transport/http/md5_checksum.go","lines":[13,13],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/gophercloud/gophercloud/v2","file":"openstack/compute/v2/servers/results.go","lines":[124,124],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth","file":"internal/jwt/jwt.go","lines":[195,195],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth","file":"internal/jwt/jwt.go","lines":[202,202],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/oauth2","file":"jws/jws.go","lines":[179,179],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa.go","lines":[65,65],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa_pss.go","lines":[103,103],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ecdsa.go","lines":[83,83],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ecdsa.go","lines":[111,111],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ed25519.go","lines":[49,49],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"k8s.io/client-go","file":"util/cert/cert.go","lines":[173,173],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"k8s.io/client-go","file":"util/cert/cert.go","lines":[206,206],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"k8s.io/client-go","file":"util/keyutil/key.go","lines":[46,46],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"}
]}
```