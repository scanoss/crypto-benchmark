Reachability here is judged from imports and enclosing functions, because no Go toolchain was available. Without one I couldn't build a call graph, so it's less rigorous than a tool-built one. I counted a function as reachable when the application's code calls it, or when a reachable function in another dependency calls it, including through interfaces.

The list covers direct calls to the stdlib RSA, DSA, ECDSA, ECDH, Ed25519, X25519, MD5 and SHA-1 APIs, plus the aliased circl x25519/ed25519 calls in ProtonMail. I left out two groups: bare x509 key-parsing calls, and example, test-helper and TPM 1.2 files. I included `hmac.New(sha1.New / md5.New, …)` lines as HMAC claims. Some TPM 1.2 helper code is also left out.

**Reachable**
- **`golang-jwt/jwt/v5`:** ECDSA, Ed25519, RSA-PKCS1 and RSA-PSS sign and verify are reachable. The app's OAuth2 provider uses them.
- **`ProtonMail/go-crypto` openpgp v1:** the OpenPGP key generation, signing and verification used by the package registries, GPG key checking and `openpgp.NewEntity` are reachable. That covers RSA, DSA, ECDSA, ECDH, Ed25519 and X25519, plus the SHA-1 fingerprint and MDC hashes.
- **`golang.org/x/crypto/ssh`:**
  - The SSH server and key handling reach ECDH, X25519, RSA, ECDSA and Ed25519.
  - They also reach the `mldsa.go` Ed25519 hybrid and the HMAC-SHA1 MAC.
  - `curve25519` is reachable through the SSH key exchange.
  - The legacy MD5 fingerprint is not reachable, because the app only calls `FingerprintSHA256`.
- **`42wim/httpsig` and the `x/crypto/ed25519` wrapper:** RSA, ECDSA and Ed25519 are reachable. The wrapper's `Sign` and `Verify` are called; its `GenerateKey` and `NewKeyFromSeed` are not.
- **`go-webauthn/webauthn`:** Ed25519, ECDSA, RSA and P-256 ECDH, plus the SHA-1 key identifier, are reachable.
- **Database drivers:**
  - The MySQL driver reaches Ed25519 parsec auth, SHA-1 native auth and RSA-OAEP with SHA-1.
  - `lib/pq` reaches MD5 password auth.
  - `go-mssqldb` reaches MD5 in its NTLM and channel-binding code.
- **`minio-go`:** MD5, SHA-1 and HMAC-SHA1 (the V2 signer) are reachable. The app's S3 storage uses them.
- **Other reachable hashes and MACs:**
  - `pquerna/otp` reaches SHA-1 and MD5 through TOTP.
  - `go-ntlmssp` reaches HMAC-MD5.
  - `coder/websocket` reaches SHA-1.
  - `rardecode` reaches SHA-1 through `mholt/archives`.
  - `mrjones/oauth` reaches HMAC-SHA1 through the goth Twitter provider.
  - `miekg/dns` reaches HMAC-SHA1 through `Client` TSIG, only when a TSIG secret is set.
- **ACME:**
  - `certmagic` and `mholt/acmez` are reachable from `cmd/web_acme.go`.
  - They reach ECDSA key generation, Ed25519 and RSA key generation, and ECDSA signing for ACME JWS.
- **`go-mail` DKIM:** the Ed25519 DKIM signer is reachable only if a DKIM signer is set on the message, which the app doesn't do. The `Msg` write path calls it, so a static call graph reaches it.

**Unreachable**
- **ProtonMail openpgp v2:** nothing imports it.
- **circl:** the hybrid KEM, X-Wing, HPKE and Ed25519-Dilithium2 code isn't imported by ProtonMail.
- **`miekg/dns`:** DNSSEC verify, key generation, SIG(0) and NSEC3 hashing are not called. `certmagic` only uses `Client` and `Msg`.
- **`go-mssqldb`:** the Always Encrypted key providers (`aecmk` localcert and akv) and the always-encrypted package are not imported.
- **Never called by the app:**
  - `go-ldap` MD5 bind
  - goth `lastfm`
  - `uuid` v3 and v5
  - `go-redis` `NewScript`
  - `go-github` signature validation
  - `xorm` `Md5`
  - `md5-simd` `StdlibHasher`
  - the mrjones RSA signer
  - the `x/oauth2` JWS signer
- **Not imported at all:**
  - `x/crypto` otr, pkcs12, nacl, `acme`/`autocert`, `x509roots/nss` and `ssh/agent`
  - `x/net` websocket and xsrftoken
  - `x/mod` sumdb
  - `prometheus/common/config`
  - the protobuf corpus generator
  - `go-mail` SMTP auth, because the app never builds a `go-mail` client
- **`go-tpm` `tpm2`:** the two RSA-OAEP calls are in packages the app never calls into.

```json
{"claims": [
{"component":"github.com/golang-jwt/jwt/v5","file":"ecdsa.go","lines":[83,83],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ecdsa.go","lines":[111,111],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ed25519.go","lines":[49,49],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ed25519.go","lines":[73,73],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa.go","lines":[65,65],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa.go","lines":[88,88],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa_pss.go","lines":[103,103],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa_pss.go","lines":[127,127],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/key_generation.go","lines":[308,308],"algorithm":"ECDSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/key_generation.go","lines":[314,314],"algorithm":"Ed25519","what":"key-generation","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/key_generation.go","lines":[389,389],"algorithm":"ECDH","what":"key-generation","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/key_generation.go","lines":[391,391],"algorithm":"X25519","what":"key-generation","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/key_generation.go","lines":[424,424],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/packet/private_key.go","lines":[616,616],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/packet/private_key.go","lines":[773,773],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/packet/symmetrically_encrypted_mdc.go","lines":[62,62],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/packet/symmetrically_encrypted_mdc.go","lines":[251,251],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/packet/public_key.go","lines":[378,378],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/packet/public_key.go","lines":[1038,1038],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/packet/public_key.go","lines":[1050,1050],"algorithm":"DSA","what":"signature","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/packet/public_key.go","lines":[1056,1056],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/packet/public_key.go","lines":[1068,1068],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/packet/signature.go","lines":[1016,1016],"algorithm":"DSA","what":"signature","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/packet/signature.go","lines":[1024,1024],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/packet/signature.go","lines":[1046,1046],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/packet/encrypted_key.go","lines":[199,199],"algorithm":"ECDH","what":"public-key-encryption","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/packet/encrypted_key.go","lines":[201,201],"algorithm":"X25519","what":"public-key-encryption","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/packet/encrypted_key.go","lines":[471,471],"algorithm":"RSA","what":"public-key-encryption","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/packet/encrypted_key.go","lines":[517,517],"algorithm":"ECDH","what":"public-key-encryption","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/packet/encrypted_key.go","lines":[545,545],"algorithm":"X25519","what":"public-key-encryption","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/internal/ecc/generic.go","lines":[69,69],"algorithm":"ECDH","what":"key-generation","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/internal/ecc/generic.go","lines":[79,79],"algorithm":"ECDSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/internal/ecc/generic.go","lines":[93,93],"algorithm":"ECDH","what":"key-exchange","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/internal/ecc/generic.go","lines":[125,125],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/internal/ecc/generic.go","lines":[130,130],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/internal/ecc/ed25519.go","lines":[84,84],"algorithm":"Ed25519","what":"key-generation","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/internal/ecc/ed25519.go","lines":[105,105],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/internal/ecc/ed25519.go","lines":[110,110],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/internal/ecc/curve25519.go","lines":[93,93],"algorithm":"X25519","what":"key-generation","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/internal/ecc/curve25519.go","lines":[128,128],"algorithm":"X25519","what":"key-exchange","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/internal/ecc/curve25519.go","lines":[152,152],"algorithm":"X25519","what":"key-exchange","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/x25519/x25519.go","lines":[76,76],"algorithm":"X25519","what":"key-generation","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/x25519/x25519.go","lines":[97,97],"algorithm":"X25519","what":"key-exchange","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/x25519/x25519.go","lines":[122,122],"algorithm":"X25519","what":"key-exchange","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/ed25519/ed25519.go","lines":[67,67],"algorithm":"Ed25519","what":"key-generation","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/ed25519/ed25519.go","lines":[80,80],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/ed25519/ed25519.go","lines":[85,85],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/v2/key_generation.go","lines":[388,388],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/v2/key_generation.go","lines":[394,394],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/v2/key_generation.go","lines":[469,469],"algorithm":"ECDH","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/v2/key_generation.go","lines":[471,471],"algorithm":"X25519","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/v2/key_generation.go","lines":[504,504],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/cloudflare/circl","file":"kem/hybrid/xkem.go","lines":[74,74],"algorithm":"X25519","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/cloudflare/circl","file":"kem/hybrid/xkem.go","lines":[144,144],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"github.com/cloudflare/circl","file":"kem/xwing/xwing.go","lines":[127,127],"algorithm":"X25519","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/cloudflare/circl","file":"kem/xwing/xwing.go","lines":[254,254],"algorithm":"X25519","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/cloudflare/circl","file":"kem/xwing/xwing.go","lines":[258,258],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"github.com/cloudflare/circl","file":"kem/xwing/xwing.go","lines":[292,292],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"github.com/cloudflare/circl","file":"hpke/xkem.go","lines":[35,35],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"github.com/cloudflare/circl","file":"hpke/xkem.go","lines":[153,153],"algorithm":"X25519","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/cloudflare/circl","file":"sign/eddilithium2/eddilithium.go","lines":[75,75],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/cloudflare/circl","file":"sign/eddilithium2/eddilithium.go","lines":[88,88],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"github.com/cloudflare/circl","file":"sign/eddilithium2/eddilithium.go","lines":[104,104],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"github.com/cloudflare/circl","file":"sign/eddilithium2/eddilithium.go","lines":[128,128],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/kex.go","lines":[226,226],"algorithm":"ECDH","what":"key-exchange","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"ssh/kex.go","lines":[337,337],"algorithm":"ECDH","what":"key-exchange","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"ssh/kex.go","lines":[474,474],"algorithm":"X25519","what":"key-exchange","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"ssh/kex.go","lines":[507,507],"algorithm":"X25519","what":"key-exchange","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"ssh/kex.go","lines":[551,551],"algorithm":"X25519","what":"key-exchange","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"ssh/mlkem.go","lines":[65,65],"algorithm":"X25519","what":"key-exchange","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"ssh/mlkem.go","lines":[122,122],"algorithm":"X25519","what":"key-exchange","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[613,613],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[680,680],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[776,776],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[923,923],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[1034,1034],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[1753,1753],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/mldsa.go","lines":[340,340],"algorithm":"Ed25519","what":"key-generation","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"ssh/mldsa.go","lines":[368,368],"algorithm":"Ed25519","what":"key","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"ssh/mldsa.go","lines":[454,454],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"ssh/mldsa.go","lines":[510,510],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"ssh/mac.go","lines":[79,79],"algorithm":"SHA-1","what":"mac","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"ssh/mac.go","lines":[82,82],"algorithm":"SHA-1","what":"mac","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"curve25519/curve25519.go","lines":[39,39],"algorithm":"X25519","what":"key-exchange","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"curve25519/curve25519.go","lines":[78,78],"algorithm":"X25519","what":"key-exchange","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"ed25519/ed25519.go","lines":[65,65],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"ed25519/ed25519.go","lines":[71,71],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"ed25519/ed25519.go","lines":[51,51],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ed25519/ed25519.go","lines":[59,59],"algorithm":"Ed25519","what":"key","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/agent/server.go","lines":[297,297],"algorithm":"Ed25519","what":"key","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/agent/server.go","lines":[342,342],"algorithm":"Ed25519","what":"key","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/agent/client.go","lines":[607,607],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/knownhosts/knownhosts.go","lines":[543,543],"algorithm":"SHA-1","what":"mac","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"nacl/sign/sign.go","lines":[31,31],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"nacl/sign/sign.go","lines":[44,44],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"nacl/sign/sign.go","lines":[61,61],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"nacl/box/box.go","lines":[71,71],"algorithm":"X25519","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"nacl/box/box.go","lines":[92,92],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"otr/otr.go","lines":[897,897],"algorithm":"SHA-1","what":"mac","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"otr/otr.go","lines":[1009,1009],"algorithm":"SHA-1","what":"mac","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"otr/otr.go","lines":[1086,1086],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"otr/otr.go","lines":[1221,1221],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"otr/otr.go","lines":[1232,1232],"algorithm":"DSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"otr/otr.go","lines":[1242,1242],"algorithm":"DSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"otr/otr.go","lines":[1275,1275],"algorithm":"DSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"otr/otr.go","lines":[1278,1278],"algorithm":"DSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"pkcs12/mac.go","lines":[45,45],"algorithm":"SHA-1","what":"mac","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"pkcs12/pbkdf.go","lines":[19,19],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"x509roots/nss/parser.go","lines":[99,99],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"acme/autocert/autocert.go","lines":[636,636],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"acme/autocert/autocert.go","lines":[638,638],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"acme/autocert/autocert.go","lines":[940,940],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"acme/acme.go","lines":[787,787],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/42wim/httpsig","file":"algorithms.go","lines":[231,231],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/42wim/httpsig","file":"algorithms.go","lines":[243,243],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/42wim/httpsig","file":"algorithms.go","lines":[269,269],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"github.com/42wim/httpsig","file":"algorithms.go","lines":[278,278],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"github.com/42wim/httpsig","file":"algorithms.go","lines":[338,338],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/42wim/httpsig","file":"algorithms.go","lines":[365,365],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/go-webauthn/webauthn","file":"protocol/webauthncose/webauthncose.go","lines":[86,86],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"github.com/go-webauthn/webauthn","file":"protocol/webauthncose/webauthncose.go","lines":[136,136],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/go-webauthn/webauthn","file":"protocol/webauthncose/webauthncose.go","lines":[178,178],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/go-webauthn/webauthn","file":"protocol/webauthncose/webauthncose.go","lines":[182,182],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/go-webauthn/webauthn","file":"protocol/webauthncose/webauthncose.go","lines":[250,250],"algorithm":"ECDH","what":"key","verdict":"reachable"},
{"component":"github.com/go-webauthn/webauthn","file":"protocol/metadata.go","lines":[265,265],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql","file":"auth_parsec.go","lines":[68,68],"algorithm":"Ed25519","what":"key","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql","file":"auth_parsec.go","lines":[74,74],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql","file":"auth_mysql_native.go","lines":[42,42],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql","file":"auth_sha256.go","lines":[143,144],"algorithm":"RSA","what":"public-key-encryption","verdict":"reachable"},
{"component":"github.com/lib/pq","file":"conn.go","lines":[1482,1482],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"github.com/microsoft/go-mssqldb","file":"integratedauth/channel_binding.go","lines":[109,109],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"github.com/microsoft/go-mssqldb","file":"integratedauth/ntlm/ntlm.go","lines":[200,200],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"github.com/microsoft/go-mssqldb","file":"integratedauth/ntlm/ntlm.go","lines":[220,220],"algorithm":"MD5","what":"mac","verdict":"reachable"},
{"component":"github.com/microsoft/go-mssqldb","file":"aecmk/localcert/keyprovider.go","lines":[81,81],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/microsoft/go-mssqldb","file":"aecmk/localcert/keyprovider.go","lines":[172,172],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"github.com/microsoft/go-mssqldb","file":"aecmk/localcert/keyprovider.go","lines":[186,186],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/microsoft/go-mssqldb","file":"aecmk/akv/keyprovider.go","lines":[133,133],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"github.com/microsoft/go-mssqldb","file":"internal/github.com/swisscom/mssql-always-encrypted/pkg/alwaysencrypted.go","lines":[26,26],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/microsoft/go-mssqldb","file":"internal/github.com/swisscom/mssql-always-encrypted/pkg/alwaysencrypted.go","lines":[36,36],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"github.com/minio/minio-go/v7","file":"utils.go","lines":[646,646],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"github.com/minio/minio-go/v7","file":"checksum.go","lines":[249,249],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/minio/minio-go/v7","file":"checksum.go","lines":[255,255],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"github.com/minio/minio-go/v7","file":"pkg/encrypt/server-side.go","lines":[158,158],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"github.com/minio/minio-go/v7","file":"pkg/encrypt/server-side.go","lines":[169,169],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"github.com/minio/minio-go/v7","file":"pkg/credentials/file_aws_credentials.go","lines":[279,279],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/minio/minio-go/v7","file":"pkg/signer/request-signature-v2.go","lines":[77,77],"algorithm":"SHA-1","what":"mac","verdict":"reachable"},
{"component":"github.com/minio/minio-go/v7","file":"pkg/signer/request-signature-v2.go","lines":[107,107],"algorithm":"SHA-1","what":"mac","verdict":"reachable"},
{"component":"github.com/minio/minio-go/v7","file":"pkg/signer/request-signature-v2.go","lines":[146,146],"algorithm":"SHA-1","what":"mac","verdict":"reachable"},
{"component":"github.com/minio/md5-simd","file":"md5.go","lines":[42,42],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/pquerna/otp","file":"otp.go","lines":[230,230],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/pquerna/otp","file":"otp.go","lines":[236,236],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"github.com/Azure/go-ntlmssp","file":"nlmp.go","lines":[52,52],"algorithm":"MD5","what":"mac","verdict":"reachable"},
{"component":"github.com/coder/websocket","file":"accept.go","lines":[392,392],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/nwaples/rardecode/v2","file":"archive15.go","lines":[91,91],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/mrjones/oauth","file":"oauth.go","lines":[1102,1102],"algorithm":"SHA-1","what":"mac","verdict":"reachable"},
{"component":"github.com/mrjones/oauth","file":"oauth.go","lines":[1160,1160],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/mrjones/oauth","file":"oauth.go","lines":[1188,1188],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/caddyserver/certmagic","file":"account.go","lines":[105,105],"algorithm":"ECDSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/caddyserver/certmagic","file":"crypto.go","lines":[374,374],"algorithm":"Ed25519","what":"key-generation","verdict":"reachable"},
{"component":"github.com/caddyserver/certmagic","file":"crypto.go","lines":[377,377],"algorithm":"ECDSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/caddyserver/certmagic","file":"crypto.go","lines":[379,379],"algorithm":"ECDSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/caddyserver/certmagic","file":"crypto.go","lines":[381,381],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/caddyserver/certmagic","file":"crypto.go","lines":[383,383],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/caddyserver/certmagic","file":"crypto.go","lines":[385,385],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/mholt/acmez/v3","file":"tlsalpn01.go","lines":[67,67],"algorithm":"ECDSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/mholt/acmez/v3","file":"acme/jws.go","lines":[211,211],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/miekg/dns","file":"tsig.go","lines":[46,46],"algorithm":"SHA-1","what":"mac","verdict":"reachable"},
{"component":"github.com/miekg/dns","file":"nsecx.go","lines":[29,29],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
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
{"component":"github.com/wneessen/go-mail","file":"internal/dkim/dkim.go","lines":[383,383],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"github.com/wneessen/go-mail","file":"smtp/auth_cram_md5.go","lines":[41,41],"algorithm":"MD5","what":"mac","verdict":"unreachable"},
{"component":"github.com/wneessen/go-mail","file":"smtp/auth_scram.go","lines":[45,45],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/wneessen/go-mail","file":"smtp/auth_scram.go","lines":[67,67],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/wneessen/go-mail","file":"internal/ntlm/ntlm.go","lines":[40,40],"algorithm":"MD5","what":"mac","verdict":"unreachable"},
{"component":"github.com/wneessen/go-mail","file":"internal/ntlm/ntlm_session.go","lines":[184,184],"algorithm":"MD5","what":"mac","verdict":"unreachable"},
{"component":"github.com/go-ldap/ldap/v3","file":"bind.go","lines":[455,455],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/markbates/goth","file":"providers/lastfm/lastfm.go","lines":[217,217],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/uuid","file":"hash.go","lines":[50,50],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/uuid","file":"hash.go","lines":[58,58],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/redis/go-redis/v9","file":"script.go","lines":[47,47],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"xorm.io/xorm","file":"caches/encode.go","lines":[18,18],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/net","file":"websocket/hybi.go","lines":[391,391],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/net","file":"xsrftoken/xsrf.go","lines":[47,47],"algorithm":"SHA-1","what":"mac","verdict":"unreachable"},
{"component":"golang.org/x/mod","file":"sumdb/note/note.go","lines":[270,270],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/mod","file":"sumdb/note/note.go","lines":[328,328],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/mod","file":"sumdb/note/note.go","lines":[365,365],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/oauth2","file":"jws/jws.go","lines":[160,160],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/oauth2","file":"jws/jws.go","lines":[179,179],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/prometheus/common","file":"config/generate.go","lines":[78,78],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/prometheus/common","file":"config/generate.go","lines":[120,120],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"google.golang.org/protobuf","file":"internal/cmd/generate-corpus/main.go","lines":[117,117],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/go-tpm","file":"tpm2/labeled_kem_rsa.go","lines":[97,97],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"github.com/google/go-tpm","file":"legacy/tpm2/credactivation/credential_activation.go","lines":[161,161],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"}
]}
```