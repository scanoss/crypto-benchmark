Prometheus's dependencies reach these RSA, ECDSA and SHA-1 uses from `app/cmd/prometheus`. No DSA, X25519 or MD5 use is reachable. The ones below that it never calls are listed after the reachable ones.

I had no Go toolchain, so there is no real call graph behind this. I built the package import closure from the entry point with a script. I then followed callers by hand for each call site inside the packages that closure includes. Two simplifications affect the result:
- I treated calls that only select a curve, such as `elliptic.P256()`, as not being uses. Examples are `v4a.go:60` and the ssh and DNSSEC curve setup.
- I did not count x509 or TLS helper calls that do not name an algorithm.

**Reachable**
- **`ovh/ovh.go:365` (go-ovh):** `NewRequest` computes a SHA-1 signature. The OVH cloud service discovery calls it.
- **`ssocreds/sso_cached_token.go:32` (aws-sdk-go-v2/credentials):** SHA-1 of the SSO cache key. It is reached through `config`.
- **`logincreds/dpop.go:65` (aws-sdk-go-v2/credentials):** ECDSA signing of the DPoP proof. The login-credentials path is reachable through `config`.
- **`oci-go-sdk` `common/http_signer.go:301` and `:303`:** RSA-PSS and RSA PKCS#1 v1.5 request signing in `computeSignature`. The Oracle Cloud discovery reaches it.
- **`oci-go-sdk` `common/auth/federation_client.go:701`:** RSA key generation for the instance-principal session key.
- **`golang-jwt/jwt/v5` `rsa.go:88`:** RS256 signing. `prometheus/common` OAuth2 assertions use it.
- **`golang-jwt/jwt/v5` `rsa_pss.go:127`:** PS256 signing. The Microsoft authentication library (MSAL) uses it for certificate assertions.
- **MSAL `accesstokens.go:161`:** SHA-1 thumbprint of the client certificate. The Azure AD remote-write path reaches it.
- **MSAL `managedidentity/servicefabric.go:120`:** SHA-1 certificate thumbprint pin. It runs only if the Service Fabric managed-identity source is chosen.
- **`golang.org/x/oauth2/jws/jws.go:160`:** RSA signing in `jws.Encode`. The Google JWT token source and `jwt.Config` call it.

**Unreachable** (the package is in the import closure, but nothing reachable calls the function)
- **`miekg/dns`:** the DNSSEC, SIG(0) and key-generation code is never called. The listed files are `dnssec.go`, `dnssec_keygen.go`, `dnssec_keyscan.go`, `sig0.go` and `nsecx.go`. Prometheus's DNS discovery only does lookups.
- **`golang-jwt/jwt/v5` verify paths and the ECDSA and Ed25519 methods:** `Verify`/`Sign` in `rsa.go:65`, `rsa_pss.go:103`, `ecdsa.go:83` and `:111`, and `ed25519.go:49`. Nothing reachable parses with verification. The `stackit-sdk-go` calls use `ParseUnverified`.
- **`oci-go-sdk`:** `federation_client.go:763`, `federation_client.go:961` and `workload_identity_federation.go:178`. They serve the cacheable session key, token-exchange and workload-identity flows, which are not used.
- **`google/uuid` `hash.go:50`, `:58`:** `NewMD5` and `NewSHA1` have no callers.
- **`go-zookeeper/zk` `util.go:29`:** `DigestACL` has no callers.
- **`aws-sdk-go-v2` `v4a`:** `ecc.go:70` is never called.
- **`smithy-go` `md5_checksum.go:13`:** `AddContentChecksumMiddleware` has no reachable caller.
- **`gophercloud` `results.go:124`:** the password decryption is never called.
- **`gorilla/websocket` `util.go:20`:** it is only used through the Nomad `Exec` API, which is not called.
- **`golang.org/x/crypto` `pkcs12/pbkdf.go:19`:** nothing calls it.
- **`golang.org/x/oauth2/jws/jws.go:179`:** nothing calls `jws.Verify`.
- **`cloud.google.com/go/auth` `internal/jwt/jwt.go:195`, `:202`:** nothing calls `VerifyJWS`.
- **`k8s.io/client-go`:** `util/keyutil/key.go:46` and `util/cert/cert.go:173`, `:206`. Nothing calls the key and certificate generation.

Other dependencies with these calls, such as the `x/crypto` ssh, otr, acme and ocsp packages, `aws-sdk-go` v1, `alertmanager` and `hcloud-go`, are outside the import closure, so they are unreachable. I did not list them as claims.

```json
{"claims": [
{"component": "github.com/ovh/go-ovh", "file": "ovh/ovh.go", "lines": [365, 365], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "github.com/aws/aws-sdk-go-v2/credentials", "file": "ssocreds/sso_cached_token.go", "lines": [32, 32], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "github.com/aws/aws-sdk-go-v2/credentials", "file": "logincreds/dpop.go", "lines": [65, 65], "algorithm": "ECDSA", "what": "signature", "verdict": "reachable"},
{"component": "github.com/oracle/oci-go-sdk/v65", "file": "common/http_signer.go", "lines": [301, 301], "algorithm": "RSA", "what": "signature", "verdict": "reachable"},
{"component": "github.com/oracle/oci-go-sdk/v65", "file": "common/http_signer.go", "lines": [303, 303], "algorithm": "RSA", "what": "signature", "verdict": "reachable"},
{"component": "github.com/oracle/oci-go-sdk/v65", "file": "common/auth/federation_client.go", "lines": [701, 701], "algorithm": "RSA", "what": "key-generation", "verdict": "reachable"},
{"component": "github.com/golang-jwt/jwt/v5", "file": "rsa.go", "lines": [88, 88], "algorithm": "RSA", "what": "signature", "verdict": "reachable"},
{"component": "github.com/golang-jwt/jwt/v5", "file": "rsa_pss.go", "lines": [127, 127], "algorithm": "RSA", "what": "signature", "verdict": "reachable"},
{"component": "github.com/AzureAD/microsoft-authentication-library-for-go", "file": "apps/internal/oauth/ops/accesstokens/accesstokens.go", "lines": [161, 161], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "github.com/AzureAD/microsoft-authentication-library-for-go", "file": "apps/managedidentity/servicefabric.go", "lines": [120, 120], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "golang.org/x/oauth2", "file": "jws/jws.go", "lines": [160, 160], "algorithm": "RSA", "what": "signature", "verdict": "reachable"},
{"component": "github.com/miekg/dns", "file": "dnssec_keyscan.go", "lines": [140, 140], "algorithm": "Ed25519", "what": "key", "verdict": "unreachable"},
{"component": "github.com/miekg/dns", "file": "dnssec.go", "lines": [441, 441], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "github.com/miekg/dns", "file": "dnssec.go", "lines": [455, 455], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "github.com/miekg/dns", "file": "dnssec.go", "lines": [466, 466], "algorithm": "Ed25519", "what": "signature", "verdict": "unreachable"},
{"component": "github.com/miekg/dns", "file": "dnssec_keygen.go", "lines": [47, 47], "algorithm": "RSA", "what": "key-generation", "verdict": "unreachable"},
{"component": "github.com/miekg/dns", "file": "dnssec_keygen.go", "lines": [61, 61], "algorithm": "ECDSA", "what": "key-generation", "verdict": "unreachable"},
{"component": "github.com/miekg/dns", "file": "dnssec_keygen.go", "lines": [68, 68], "algorithm": "Ed25519", "what": "key-generation", "verdict": "unreachable"},
{"component": "github.com/miekg/dns", "file": "nsecx.go", "lines": [29, 29], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "github.com/miekg/dns", "file": "sig0.go", "lines": [171, 171], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "github.com/miekg/dns", "file": "sig0.go", "lines": [178, 178], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "github.com/miekg/dns", "file": "sig0.go", "lines": [186, 186], "algorithm": "Ed25519", "what": "signature", "verdict": "unreachable"},
{"component": "github.com/golang-jwt/jwt/v5", "file": "rsa.go", "lines": [65, 65], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "github.com/golang-jwt/jwt/v5", "file": "rsa_pss.go", "lines": [103, 103], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "github.com/golang-jwt/jwt/v5", "file": "ecdsa.go", "lines": [83, 83], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "github.com/golang-jwt/jwt/v5", "file": "ecdsa.go", "lines": [111, 111], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "github.com/golang-jwt/jwt/v5", "file": "ed25519.go", "lines": [49, 49], "algorithm": "Ed25519", "what": "signature", "verdict": "unreachable"},
{"component": "github.com/oracle/oci-go-sdk/v65", "file": "common/auth/federation_client.go", "lines": [763, 763], "algorithm": "RSA", "what": "key-generation", "verdict": "unreachable"},
{"component": "github.com/oracle/oci-go-sdk/v65", "file": "common/auth/federation_client.go", "lines": [961, 961], "algorithm": "RSA", "what": "key-generation", "verdict": "unreachable"},
{"component": "github.com/oracle/oci-go-sdk/v65", "file": "common/auth/workload_identity_federation.go", "lines": [178, 178], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "github.com/google/uuid", "file": "hash.go", "lines": [50, 50], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "github.com/google/uuid", "file": "hash.go", "lines": [58, 58], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "github.com/go-zookeeper/zk", "file": "util.go", "lines": [29, 29], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "github.com/aws/aws-sdk-go-v2/internal/v4a", "file": "internal/crypto/ecc.go", "lines": [70, 70], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "github.com/aws/smithy-go", "file": "transport/http/md5_checksum.go", "lines": [13, 13], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "github.com/gophercloud/gophercloud/v2", "file": "openstack/compute/v2/servers/results.go", "lines": [124, 124], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "unreachable"},
{"component": "github.com/gorilla/websocket", "file": "util.go", "lines": [20, 20], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "golang.org/x/crypto", "file": "pkcs12/pbkdf.go", "lines": [19, 19], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "golang.org/x/oauth2", "file": "jws/jws.go", "lines": [179, 179], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "cloud.google.com/go/auth", "file": "internal/jwt/jwt.go", "lines": [195, 195], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "cloud.google.com/go/auth", "file": "internal/jwt/jwt.go", "lines": [202, 202], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "k8s.io/client-go", "file": "util/keyutil/key.go", "lines": [46, 46], "algorithm": "ECDSA", "what": "key-generation", "verdict": "unreachable"},
{"component": "k8s.io/client-go", "file": "util/cert/cert.go", "lines": [173, 173], "algorithm": "RSA", "what": "key-generation", "verdict": "unreachable"},
{"component": "k8s.io/client-go", "file": "util/cert/cert.go", "lines": [206, 206], "algorithm": "RSA", "what": "key-generation", "verdict": "unreachable"}
]}
```