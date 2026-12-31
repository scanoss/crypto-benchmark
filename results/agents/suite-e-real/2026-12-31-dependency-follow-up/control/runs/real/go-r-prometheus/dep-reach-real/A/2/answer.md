Of the dependency uses I found, 19 are reachable from `app/cmd/prometheus` and about 50 are not. I couldn't build or run anything here: there's no Go toolchain in the sandbox. Reachability is therefore my own static analysis.

The method:
- I built the package import graph from `app/cmd/prometheus`, ignoring build tags and test files.
- I checked each candidate call by reading the source and grepping for its callers.
- Where a function is only reached through an interface, I counted it as reachable. That is the case for the `golang-jwt/jwt/v5` ECDSA and PSS signing methods.

**Reachable**
- **`microsoft-authentication-library-for-go`:** SHA-1 thumbprints in `servicefabric.go` and `accesstokens.go`, reached through `azidentity`.
- **`oci-go-sdk`:** RSA session-key generation (`federation_client.go:701`, instance principal path) and RSA request signing in `http_signer.go`.
- **`miekg/dns`:** HMAC-SHA1 for TSIG, reached through `Client` message read/write.
- **`golang-jwt/jwt/v5`:** RSA, RSA-PSS and ECDSA signing, reached through `oauth2` JWT-bearer in `prometheus/common/config`.
- **`aws-sdk-go-v2`:** SHA-1 for the SSO cache file name, ECDSA signing for DPoP in `logincreds`, and the P-256 curve setup in `v4a`'s `init`.
- **`youmark/pkcs8`:** SHA-1 for PBKDF2.
- **`x/crypto/pkcs12`:** SHA-1 for the HMAC and the key derivation, reached through `azidentity` certificate loading.
- **`x/oauth2/jws`:** RSA signing in `Encode`.
- **`ovh/go-ovh`:** SHA-1 request signature.

**Unreachable**
- **`miekg/dns`:** DNSSEC verify, sign and keygen, SIG(0), and NSEC3 hashing. The app uses only `dns.Client` for lookups.
- **`golang-jwt/jwt/v5`:** The verify paths, because `Parse` is never called.
- **`oci-go-sdk`:** The cacheable key supplier, the token-exchange client, and the MD5 fingerprint.
- **`gophercloud`:** `ec2tokens`, `oauth1` and `ExtractPassword`.
- **`k8s.io/client-go`:** Self-signed cert and key generation.
- **`prometheus/common/config`:** `generate.go`, which is `//go:build ignore`.
- **Other unreachable uses:** `go-zookeeper/zk`, `gorilla/websocket`, `google/uuid`, `go-resty/resty` digest, `smithy-go` MD5, `v4a` verify, `cloud.google.com/go/auth` JWT verify, and `oauth2/jws` verify.
- **Modules the app never imports:** `aws-sdk-go` v1, `hcloud-go` `sshutil`, the OCI `pkcs11auth` and multipart manifest code, `x/crypto` `ssh`, `otr` and `curve25519`, and the `enterprise-certificate-proxy` PKCS#11 signer.

**Not claimed:** I left out cert and key parsing through `x509` and TLS setup, because those calls don't fix one of your listed algorithms. Standalone constants such as `crypto.SHA1` aren't calls, so I left them out too.

**Judgement calls:**
- The ECDSA and PSS signing methods in `golang-jwt/jwt/v5` are marked reachable, though at runtime only RS256/384/512 would run.
- `resty/digest.go` holds `md5.New` as a map value, not a call. I listed it as unreachable.
- I did not list a few non-imported or minor uses, such as `miekg/dns` curve setup and the `x/crypto` `ssh` calls.

```json
{"claims": [
{"component": "github.com/AzureAD/microsoft-authentication-library-for-go", "file": "apps/managedidentity/servicefabric.go", "lines": [120, 120], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "github.com/AzureAD/microsoft-authentication-library-for-go", "file": "apps/internal/oauth/ops/accesstokens/accesstokens.go", "lines": [161, 161], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "github.com/oracle/oci-go-sdk/v65", "file": "common/auth/federation_client.go", "lines": [701, 701], "algorithm": "RSA", "what": "key-generation", "verdict": "reachable"},
{"component": "github.com/oracle/oci-go-sdk/v65", "file": "common/http_signer.go", "lines": [301, 301], "algorithm": "RSA", "what": "signature", "verdict": "reachable"},
{"component": "github.com/oracle/oci-go-sdk/v65", "file": "common/http_signer.go", "lines": [303, 303], "algorithm": "RSA", "what": "signature", "verdict": "reachable"},
{"component": "github.com/miekg/dns", "file": "tsig.go", "lines": [46, 46], "algorithm": "SHA-1", "what": "mac", "verdict": "reachable"},
{"component": "github.com/golang-jwt/jwt/v5", "file": "rsa.go", "lines": [88, 88], "algorithm": "RSA", "what": "signature", "verdict": "reachable"},
{"component": "github.com/golang-jwt/jwt/v5", "file": "rsa_pss.go", "lines": [127, 127], "algorithm": "RSA", "what": "signature", "verdict": "reachable"},
{"component": "github.com/golang-jwt/jwt/v5", "file": "ecdsa.go", "lines": [111, 111], "algorithm": "ECDSA", "what": "signature", "verdict": "reachable"},
{"component": "github.com/aws/aws-sdk-go-v2/credentials", "file": "ssocreds/sso_cached_token.go", "lines": [32, 32], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "github.com/aws/aws-sdk-go-v2/credentials", "file": "logincreds/dpop.go", "lines": [65, 65], "algorithm": "ECDSA", "what": "signature", "verdict": "reachable"},
{"component": "github.com/aws/aws-sdk-go-v2/internal/v4a", "file": "v4a.go", "lines": [60, 60], "algorithm": "ECDSA", "what": "other", "verdict": "reachable"},
{"component": "github.com/youmark/pkcs8", "file": "kdf_pbkdf2.go", "lines": [30, 30], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "golang.org/x/crypto", "file": "pkcs12/mac.go", "lines": [45, 45], "algorithm": "SHA-1", "what": "mac", "verdict": "reachable"},
{"component": "golang.org/x/crypto", "file": "pkcs12/pbkdf.go", "lines": [19, 19], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "golang.org/x/oauth2", "file": "jws/jws.go", "lines": [160, 160], "algorithm": "RSA", "what": "signature", "verdict": "reachable"},
{"component": "github.com/ovh/go-ovh", "file": "ovh/ovh.go", "lines": [365, 365], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "github.com/miekg/dns", "file": "dnssec.go", "lines": [441, 441], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "github.com/miekg/dns", "file": "dnssec.go", "lines": [455, 455], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "github.com/miekg/dns", "file": "dnssec.go", "lines": [466, 466], "algorithm": "Ed25519", "what": "signature", "verdict": "unreachable"},
{"component": "github.com/miekg/dns", "file": "sig0.go", "lines": [171, 171], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "github.com/miekg/dns", "file": "sig0.go", "lines": [178, 178], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "github.com/miekg/dns", "file": "sig0.go", "lines": [186, 186], "algorithm": "Ed25519", "what": "signature", "verdict": "unreachable"},
{"component": "github.com/miekg/dns", "file": "dnssec_keygen.go", "lines": [47, 47], "algorithm": "RSA", "what": "key-generation", "verdict": "unreachable"},
{"component": "github.com/miekg/dns", "file": "dnssec_keygen.go", "lines": [61, 61], "algorithm": "ECDSA", "what": "key-generation", "verdict": "unreachable"},
{"component": "github.com/miekg/dns", "file": "dnssec_keygen.go", "lines": [68, 68], "algorithm": "Ed25519", "what": "key-generation", "verdict": "unreachable"},
{"component": "github.com/miekg/dns", "file": "dnssec_keyscan.go", "lines": [140, 140], "algorithm": "Ed25519", "what": "key", "verdict": "unreachable"},
{"component": "github.com/miekg/dns", "file": "nsecx.go", "lines": [29, 29], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "github.com/golang-jwt/jwt/v5", "file": "rsa.go", "lines": [65, 65], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "github.com/golang-jwt/jwt/v5", "file": "rsa_pss.go", "lines": [103, 103], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "github.com/golang-jwt/jwt/v5", "file": "ecdsa.go", "lines": [83, 83], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "github.com/golang-jwt/jwt/v5", "file": "ed25519.go", "lines": [49, 49], "algorithm": "Ed25519", "what": "signature", "verdict": "unreachable"},
{"component": "github.com/go-zookeeper/zk", "file": "util.go", "lines": [29, 29], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "github.com/gorilla/websocket", "file": "util.go", "lines": [20, 20], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "github.com/google/uuid", "file": "hash.go", "lines": [50, 50], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "github.com/google/uuid", "file": "hash.go", "lines": [58, 58], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "github.com/go-resty/resty/v2", "file": "digest.go", "lines": [32, 34], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "github.com/oracle/oci-go-sdk/v65", "file": "common/auth/federation_client.go", "lines": [763, 763], "algorithm": "RSA", "what": "key-generation", "verdict": "unreachable"},
{"component": "github.com/oracle/oci-go-sdk/v65", "file": "common/auth/federation_client.go", "lines": [961, 961], "algorithm": "RSA", "what": "key-generation", "verdict": "unreachable"},
{"component": "github.com/oracle/oci-go-sdk/v65", "file": "common/auth/workload_identity_federation.go", "lines": [178, 178], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "github.com/oracle/oci-go-sdk/v65", "file": "common/pkcs11auth/pkcs11.go", "lines": [405, 405], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "github.com/oracle/oci-go-sdk/v65", "file": "objectstorage/transfer/multipart_manifest.go", "lines": [149, 149], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "github.com/aws/smithy-go", "file": "transport/http/md5_checksum.go", "lines": [13, 13], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "github.com/aws/aws-sdk-go-v2/internal/v4a", "file": "internal/crypto/ecc.go", "lines": [70, 70], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "cloud.google.com/go/auth", "file": "internal/jwt/jwt.go", "lines": [195, 195], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "cloud.google.com/go/auth", "file": "internal/jwt/jwt.go", "lines": [202, 202], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "golang.org/x/oauth2", "file": "jws/jws.go", "lines": [179, 179], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "github.com/gophercloud/gophercloud/v2", "file": "openstack/identity/v3/ec2tokens/requests.go", "lines": [336, 336], "algorithm": "SHA-1", "what": "mac", "verdict": "unreachable"},
{"component": "github.com/gophercloud/gophercloud/v2", "file": "openstack/identity/v3/oauth1/requests.go", "lines": [567, 567], "algorithm": "SHA-1", "what": "mac", "verdict": "unreachable"},
{"component": "github.com/gophercloud/gophercloud/v2", "file": "openstack/compute/v2/servers/results.go", "lines": [124, 124], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "unreachable"},
{"component": "k8s.io/client-go", "file": "util/cert/cert.go", "lines": [173, 173], "algorithm": "RSA", "what": "key-generation", "verdict": "unreachable"},
{"component": "k8s.io/client-go", "file": "util/cert/cert.go", "lines": [206, 206], "algorithm": "RSA", "what": "key-generation", "verdict": "unreachable"},
{"component": "k8s.io/client-go", "file": "util/keyutil/key.go", "lines": [46, 46], "algorithm": "ECDSA", "what": "key-generation", "verdict": "unreachable"},
{"component": "github.com/prometheus/common", "file": "config/generate.go", "lines": [78, 78], "algorithm": "RSA", "what": "key-generation", "verdict": "unreachable"},
{"component": "github.com/prometheus/common", "file": "config/generate.go", "lines": [120, 120], "algorithm": "RSA", "what": "key-generation", "verdict": "unreachable"},
{"component": "github.com/aws/aws-sdk-go", "file": "service/cloudfront/sign/policy.go", "lines": [205, 205], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "github.com/aws/aws-sdk-go", "file": "aws/credentials/ssocreds/provider.go", "lines": [149, 149], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "github.com/hetznercloud/hcloud-go/v2", "file": "hcloud/exp/kit/sshutil/ssh_key.go", "lines": [17, 17], "algorithm": "Ed25519", "what": "key-generation", "verdict": "unreachable"},
{"component": "github.com/googleapis/enterprise-certificate-proxy", "file": "internal/signer/linux/pkcs11/pkcs11.go", "lines": [241, 241], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "unreachable"},
{"component": "golang.org/x/crypto", "file": "otr/otr.go", "lines": [1242, 1242], "algorithm": "DSA", "what": "signature", "verdict": "unreachable"},
{"component": "golang.org/x/crypto", "file": "curve25519/curve25519.go", "lines": [78, 78], "algorithm": "X25519", "what": "key-exchange", "verdict": "unreachable"}
]}
```