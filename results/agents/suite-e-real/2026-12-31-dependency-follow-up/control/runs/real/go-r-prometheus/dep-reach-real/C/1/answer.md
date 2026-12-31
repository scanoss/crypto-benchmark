Only a few of the uses in these dependencies are reachable from `app/cmd/prometheus`. Most of the rest sit in code the application never calls.

I couldn't run a Go call-graph tool, because Go isn't installed here. I decided reachability from the scanner's call chains, the app's imports and plugin list, and the dependency source.

**Where I went beyond the scanner**
- The scanner marked about half of these uses "unknown". I decided those by hand, so they carry more risk of error than the scanner-confirmed ones.
- Two reachable verdicts are my judgment, not a scanner-confirmed call chain:
  - The AWS SSO token SHA-1 in `credentials/ssocreds/sso_cached_token.go`.
  - The Azure certificate-assertion SHA-1 in `accesstokens.go`.
- I counted the instance-principal session-key generation (`federation_client.go:701`) and the OCI key-passphrase parser (`youmark/pkcs8`) as reachable.

**Not claimed**
- I left out type declarations and hash-table constants, such as `var rsaKey *rsa.PublicKey` and the algorithm tables in `miekg/dns` `dnssec.go` and `x/crypto` `ocsp.go`. They are not calls.
- The question named MD5, SHA-1, RSA, DSA, ECDSA, ECDH, Ed25519 and X25519, so I searched only for those. Other algorithms, such as SHA-256, are not covered here.

**Reachable**
- **`golang-jwt/jwt/v5`:**
  - It parses an RSA private key (`rsa_utils.go`) and signs with RSA (`rsa.go:88`). The STACKIT key flow (`key_flow.go:375`) triggers both.
  - `msal` also signs through jwt.
- **`oauth2` `jws.Encode`:** RSA-SHA256 signing, reached through the Google API transport.
- **`oci-go-sdk` `http_signer.go`:** RSA-PSS and RSA-PKCS1v15 request signing.
- **`oci-go-sdk` `federation_client.go:701`:** RSA key generation for instance principals.
- **`youmark/pkcs8` `kdf_pbkdf2.go`:** SHA-1 as the key-derivation hash for passphrase-protected OCI keys.
- **`x/crypto/pkcs12`:** SHA-1 and HMAC-SHA1, reached through the Azure certificate loader.
- **`msal`:**
  - A SHA-1 certificate thumbprint in `accesstokens.go`.
  - A SHA-1 Service Fabric thumbprint in `servicefabric.go`.
- **`ovh/go-ovh`:** SHA-1 when it builds a request.
- **`aws-sdk-go-v2` `ssocreds`:** SHA-1 on the cached SSO token key.

**Unreachable**
- **`x/crypto`:** the `ssh`, `acme/autocert`, `otr`, `nacl`, `ed25519`, `curve25519` and `ocsp` packages are never called. The app has no SSH, ACME, OTR or NaCl code path.
- **`miekg/dns`:** the DNSSEC, SIG(0) and TSIG code is never called. Prometheus only uses it for DNS queries.
- **Other cloud and utility libraries, including their test and fixture code:**
  - `aws-sdk-go` and `aws-sdk-go-v2`, plus `smithy-go`.
  - `gophercloud`, `hcloud-go`, `google/uuid`, `go-resty`, `go-winio`.
  - `go-zookeeper`, `gorilla/websocket`, `x/net`, `client-go`.
  - `alertmanager`, `prometheus/common` `config/generate.go`, `protobuf`, `libopenapi-validator`.
  - `go-connections`, `enterprise-certificate-proxy`, `objx`, `cloud.google.com/go/auth` and `api/idtoken`.
- **`golang-jwt/jwt/v5`:** the RSA-PSS, RSA verify, ECDSA and Ed25519 paths are unused.
- **`oci-go-sdk`:** the workload-identity federation keygen, other session-key paths, and the MD5 helpers are not reached.
- **npm packages:** the MD5 and SHA-1 uses in `react-dom`, `undici` and `vitest` are tooling, not part of the Go binary. I left them out.

```json
{"claims": [
{"component":"github.com/golang-jwt/jwt/v5@v5.3.1","file":"rsa_utils.go","lines":[26,28],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.3.1","file":"rsa.go","lines":[88,88],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/stackitcloud/stackit-sdk-go/core@v0.27.1","file":"clients/key_flow.go","lines":[375,376],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"golang.org/x/oauth2@v0.38.0","file":"jws/jws.go","lines":[160,160],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/oracle/oci-go-sdk/v65@v65.132.0","file":"common/http_signer.go","lines":[301,301],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/oracle/oci-go-sdk/v65@v65.132.0","file":"common/http_signer.go","lines":[303,303],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/oracle/oci-go-sdk/v65@v65.132.0","file":"common/auth/federation_client.go","lines":[701,701],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/youmark/pkcs8@v0.0.0-20240726163527-a2c0da244d78","file":"kdf_pbkdf2.go","lines":[30,30],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"golang.org/x/crypto@v0.60.0","file":"pkcs12/mac.go","lines":[45,45],"algorithm":"HMAC","what":"mac","verdict":"reachable"},
{"component":"golang.org/x/crypto@v0.60.0","file":"pkcs12/pbkdf.go","lines":[19,19],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/AzureAD/microsoft-authentication-library-for-go@v1.10.1","file":"apps/internal/oauth/ops/accesstokens/accesstokens.go","lines":[161,161],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/AzureAD/microsoft-authentication-library-for-go@v1.10.1","file":"apps/managedidentity/servicefabric.go","lines":[120,120],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/ovh/go-ovh@v1.10.0","file":"ovh/ovh.go","lines":[365,365],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/credentials@v1.21.4","file":"ssocreds/sso_cached_token.go","lines":[32,32],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},

{"component":"cloud.google.com/go/auth@v0.24.1-0.20261001053825-dbc26066f70a","file":"credentials/idtoken/validate.go","lines":[207,207],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth@v0.24.1-0.20261001053825-dbc26066f70a","file":"credentials/idtoken/validate.go","lines":[242,242],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth@v0.24.1-0.20261001053825-dbc26066f70a","file":"internal/jwt/jwt.go","lines":[195,195],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"cloud.google.com/go/auth@v0.24.1-0.20261001053825-dbc26066f70a","file":"internal/jwt/jwt.go","lines":[202,202],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"google.golang.org/api@v0.317.0","file":"idtoken/validate.go","lines":[206,206],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"google.golang.org/api@v0.317.0","file":"idtoken/validate.go","lines":[242,242],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/oauth2@v0.38.0","file":"jws/jws.go","lines":[179,179],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2@v1.48.1","file":"internal/awstesting/certificate_utils.go","lines":[82,82],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2@v1.48.1","file":"internal/awstesting/certificate_utils.go","lines":[133,133],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go@v1.55.8","file":"awstesting/certificate_utils.go","lines":[83,83],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go@v1.55.8","file":"awstesting/certificate_utils.go","lines":[134,134],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go@v1.55.8","file":"service/cloudfront/sign/policy.go","lines":[205,205],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go@v1.55.8","file":"service/cloudfront/sign/policy.go","lines":[200,200],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go@v1.55.8","file":"aws/credentials/ssocreds/provider.go","lines":[149,149],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go@v1.55.8","file":"aws/credentials/ssocreds/sso_cached_token.go","lines":[31,31],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go@v1.55.8","file":"private/checksum/content_md5.go","lines":[43,43],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go@v1.55.8","file":"service/s3/body_hash.go","lines":[47,47],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go@v1.55.8","file":"service/s3/body_hash.go","lines":[160,160],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go@v1.55.8","file":"service/s3/sse.go","lines":[80,80],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go@v1.55.8","file":"service/sqs/checksums.go","lines":[102,102],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/aws/smithy-go@v1.28.10","file":"transport/http/md5_checksum.go","lines":[13,13],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2/credentials@v1.21.4","file":"logincreds/dpop.go","lines":[65,65],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2/internal/v4a@v1.5.13","file":"internal/crypto/ecc.go","lines":[70,70],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/docker/go-connections@v0.8.2","file":"tlsconfig/fixtures/generate.go","lines":[64,64],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/docker/go-connections@v0.8.2","file":"tlsconfig/fixtures/generate.go","lines":[68,68],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/docker/go-connections@v0.8.2","file":"tlsconfig/fixtures/generate.go","lines":[83,83],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.3.1","file":"rsa.go","lines":[65,65],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.3.1","file":"rsa_pss.go","lines":[103,103],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.3.1","file":"rsa_pss.go","lines":[127,127],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.3.1","file":"ecdsa.go","lines":[83,83],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.3.1","file":"ecdsa.go","lines":[111,111],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.3.1","file":"ed25519.go","lines":[49,49],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"github.com/gophercloud/gophercloud/v2@v2.16.0","file":"internal/acceptance/openstack/compute/v2/compute.go","lines":[183,183],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/gophercloud/gophercloud/v2@v2.16.0","file":"internal/acceptance/openstack/keymanager/v1/keymanager.go","lines":[664,664],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/gophercloud/gophercloud/v2@v2.16.0","file":"internal/acceptance/openstack/keymanager/v1/keymanager.go","lines":[715,715],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/gophercloud/gophercloud/v2@v2.16.0","file":"openstack/compute/v2/servers/results.go","lines":[124,124],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"github.com/gophercloud/gophercloud/v2@v2.16.0","file":"openstack/identity/v3/ec2tokens/requests.go","lines":[336,336],"algorithm":"HMAC","what":"mac","verdict":"unreachable"},
{"component":"github.com/gophercloud/gophercloud/v2@v2.16.0","file":"openstack/identity/v3/oauth1/requests.go","lines":[567,567],"algorithm":"HMAC","what":"mac","verdict":"unreachable"},
{"component":"github.com/gophercloud/gophercloud/v2@v2.16.0","file":"openstack/objectstorage/v1/objects/requests.go","lines":[648,648],"algorithm":"HMAC","what":"mac","verdict":"unreachable"},
{"component":"github.com/gophercloud/gophercloud/v2@v2.16.0","file":"openstack/objectstorage/v1/objects/requests.go","lines":[241,241],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/miekg/dns@v1.1.73","file":"dnssec.go","lines":[441,441],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/miekg/dns@v1.1.73","file":"dnssec.go","lines":[455,455],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/miekg/dns@v1.1.73","file":"dnssec.go","lines":[466,466],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"github.com/miekg/dns@v1.1.73","file":"dnssec_keygen.go","lines":[47,47],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/miekg/dns@v1.1.73","file":"dnssec_keygen.go","lines":[61,61],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/miekg/dns@v1.1.73","file":"dnssec_keygen.go","lines":[68,68],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/miekg/dns@v1.1.73","file":"dnssec_keyscan.go","lines":[140,140],"algorithm":"Ed25519","what":"key","verdict":"unreachable"},
{"component":"github.com/miekg/dns@v1.1.73","file":"sig0.go","lines":[171,171],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/miekg/dns@v1.1.73","file":"sig0.go","lines":[178,178],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/miekg/dns@v1.1.73","file":"sig0.go","lines":[186,186],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"github.com/miekg/dns@v1.1.73","file":"nsecx.go","lines":[29,29],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/miekg/dns@v1.1.73","file":"tsig.go","lines":[46,46],"algorithm":"HMAC","what":"mac","verdict":"unreachable"},
{"component":"github.com/oracle/oci-go-sdk/v65@v65.132.0","file":"common/auth/federation_client.go","lines":[763,763],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/oracle/oci-go-sdk/v65@v65.132.0","file":"common/auth/federation_client.go","lines":[961,961],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/oracle/oci-go-sdk/v65@v65.132.0","file":"common/auth/workload_identity_federation.go","lines":[178,178],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/oracle/oci-go-sdk/v65@v65.132.0","file":"common/pkcs11auth/pkcs11.go","lines":[405,405],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/oracle/oci-go-sdk/v65@v65.132.0","file":"objectstorage/transfer/multipart_manifest.go","lines":[149,149],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/prometheus/common@v0.74.0","file":"config/generate.go","lines":[78,78],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/prometheus/common@v0.74.0","file":"config/generate.go","lines":[120,120],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"k8s.io/client-go@v0.37.3","file":"util/cert/cert.go","lines":[173,173],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"k8s.io/client-go@v0.37.3","file":"util/cert/cert.go","lines":[206,206],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"k8s.io/client-go@v0.37.3","file":"util/certificate/certificate_manager.go","lines":[777,777],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"k8s.io/client-go@v0.37.3","file":"util/keyutil/key.go","lines":[46,46],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/hetznercloud/hcloud-go/v2@v2.53.0","file":"hcloud/exp/kit/sshutil/ssh_key.go","lines":[17,17],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/hetznercloud/hcloud-go/v2@v2.53.0","file":"hcloud/exp/kit/sshutil/ssh_key.go","lines":[89,89],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/go-resty/resty/v2@v2.17.2","file":"digest.go","lines":[32,34],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/uuid@v1.6.0","file":"hash.go","lines":[50,50],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/uuid@v1.6.0","file":"hash.go","lines":[58,58],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/pb33f/libopenapi-validator@v0.16.5","file":"schema_validation/openapi_schemas/load_schema.go","lines":[63,66],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/prometheus/alertmanager@v0.35.1","file":"config/coordinator.go","lines":[181,181],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/go-zookeeper/zk@v1.0.4","file":"util.go","lines":[29,29],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/googleapis/enterprise-certificate-proxy@v0.3.25","file":"internal/signer/linux/pkcs11/pkcs11.go","lines":[254,254],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/gorilla/websocket@v1.5.4-0.20250319132907-e064f32e3674","file":"util.go","lines":[20,20],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/microsoft/go-winio@v0.6.4","file":"pkg/etw/provider.go","lines":[108,108],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/microsoft/go-winio@v0.6.4","file":"pkg/guid/guid.go","lines":[68,68],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/microsoft/go-winio@v0.6.4","file":"wim/wim.go","lines":[512,512],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/stretchr/objx@v0.5.3","file":"security.go","lines":[10,10],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"google.golang.org/protobuf@v1.36.12","file":"internal/cmd/generate-corpus/main.go","lines":[117,117],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"google.golang.org/protobuf@v1.36.12","file":"internal/cmd/generate-corpus/main.go","lines":[125,125],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"google.golang.org/protobuf@v1.36.12","file":"internal/cmd/generate-corpus/main.go","lines":[133,133],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/net@v0.64.0","file":"websocket/hybi.go","lines":[391,391],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/net@v0.64.0","file":"xsrftoken/xsrf.go","lines":[47,47],"algorithm":"HMAC","what":"mac","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.60.0","file":"acme/acme.go","lines":[787,787],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.60.0","file":"acme/autocert/autocert.go","lines":[636,636],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.60.0","file":"acme/autocert/autocert.go","lines":[638,638],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.60.0","file":"acme/autocert/autocert.go","lines":[940,940],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.60.0","file":"acme/autocert/internal/acmetest/ca.go","lines":[94,94],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.60.0","file":"acme/autocert/internal/acmetest/ca.go","lines":[556,556],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.60.0","file":"acme/autocert/internal/acmetest/ca.go","lines":[562,562],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.60.0","file":"acme/internal/acmeprobe/prober.go","lines":[107,107],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.60.0","file":"acme/internal/acmeprobe/prober.go","lines":[424,424],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.60.0","file":"ed25519/ed25519.go","lines":[51,51],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.60.0","file":"ed25519/ed25519.go","lines":[59,59],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.60.0","file":"ed25519/ed25519.go","lines":[65,65],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.60.0","file":"ed25519/ed25519.go","lines":[71,71],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.60.0","file":"nacl/sign/sign.go","lines":[31,31],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.60.0","file":"nacl/sign/sign.go","lines":[44,44],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.60.0","file":"nacl/sign/sign.go","lines":[61,61],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.60.0","file":"nacl/box/box.go","lines":[71,71],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.60.0","file":"nacl/box/box.go","lines":[92,92],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.60.0","file":"curve25519/curve25519.go","lines":[40,44],"algorithm":"ECDH","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.60.0","file":"curve25519/curve25519.go","lines":[79,87],"algorithm":"ECDH","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.60.0","file":"otr/otr.go","lines":[897,897],"algorithm":"HMAC","what":"mac","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.60.0","file":"otr/otr.go","lines":[1009,1009],"algorithm":"HMAC","what":"mac","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.60.0","file":"otr/otr.go","lines":[1086,1086],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.60.0","file":"otr/otr.go","lines":[1221,1221],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.60.0","file":"otr/otr.go","lines":[1232,1232],"algorithm":"DSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.60.0","file":"otr/otr.go","lines":[1242,1242],"algorithm":"DSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.60.0","file":"otr/otr.go","lines":[1275,1275],"algorithm":"DSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.60.0","file":"otr/otr.go","lines":[1278,1278],"algorithm":"DSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.60.0","file":"ssh/keys.go","lines":[613,613],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.60.0","file":"ssh/keys.go","lines":[680,680],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.60.0","file":"ssh/keys.go","lines":[776,776],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.60.0","file":"ssh/keys.go","lines":[923,923],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.60.0","file":"ssh/keys.go","lines":[1034,1034],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.60.0","file":"ssh/keys.go","lines":[1753,1753],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.60.0","file":"ssh/mldsa.go","lines":[340,340],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.60.0","file":"ssh/mldsa.go","lines":[368,368],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.60.0","file":"ssh/mldsa.go","lines":[454,454],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.60.0","file":"ssh/mldsa.go","lines":[510,510],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.60.0","file":"ssh/kex.go","lines":[474,474],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.60.0","file":"ssh/kex.go","lines":[507,507],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.60.0","file":"ssh/kex.go","lines":[551,551],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.60.0","file":"ssh/mlkem.go","lines":[65,65],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.60.0","file":"ssh/mlkem.go","lines":[122,122],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.60.0","file":"ssh/mac.go","lines":[79,79],"algorithm":"HMAC","what":"mac","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.60.0","file":"ssh/mac.go","lines":[82,82],"algorithm":"HMAC","what":"mac","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.60.0","file":"ssh/knownhosts/knownhosts.go","lines":[543,543],"algorithm":"HMAC","what":"mac","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.60.0","file":"x509roots/nss/parser.go","lines":[99,99],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"}
]}
```