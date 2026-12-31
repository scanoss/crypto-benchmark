Static reachability from the app's `main` package, worked out by hand. There is no Go toolchain here and I did no call-graph tooling. I computed the package import closure from `app/` into `deps/` with a script. For each hit I then read the callers in the source to decide whether the call is reachable.

**Reachable**
- **Storage and S3 (`minio-go`):**
  - The app's S3 storage uses `PutObject` with `SendContentMd5` and the checksum option. That reaches MD5 in `utils.go` and MD5 and SHA-1 in `checksum.go`.
  - The `FileAWSCredentials` provider reaches SHA-1 in `file_aws_credentials.go`.
- **OTP (`pquerna/otp`):** the OTP hash selector covers SHA-1 and MD5. Both are reachable at package level.
- **JWT (`golang-jwt/jwt/v5`):** the OAuth2 provider uses the RS, ES and EdDSA signing methods. That reaches the RSA PKCS#1 v1.5, ECDSA and Ed25519 sign and verify code. The RSA-PSS code is never referenced.
- **WebAuthn (`go-webauthn/webauthn`):** the passkey code verifies RSA, ECDSA and Ed25519 signatures. It also parses an ECDH P-256 key and takes SHA-1 key identifiers.
- **HTTP signatures (`42wim/httpsig`):**
  - The app only verifies. It builds the verifier from the request header, so the RSA, ECDSA and Ed25519 verify paths are all reachable.
  - Nothing calls the signing side.
- **OpenPGP (`ProtonMail/go-crypto`):** the app generates entities, signs detached signatures and verifies them. That reaches key generation and sign/verify for RSA, DSA, ECDSA and Ed25519, plus the SHA-1 key fingerprint.
- **SSH (`x/crypto/ssh`):**
  - The app parses private and authorized keys and serves SSH.
  - Server-side key exchange (ECDH, X25519) and public-key verification are reachable.
  - HMAC-SHA1 is reachable.
  - Private-key parsing is reachable. Key marshalling is also reachable, for example `MarshalPrivateKey` from `generate.go`.
  - The ML-DSA/Ed25519 composite key parse and verify paths are reachable. Its generate and sign paths are not.
- **SSH signature verification (`42wim/sshsig`):** the app uses it for verification.
- **ACME (`certmagic`, `acmez`):** `web_acme.go` calls `ManageSync`. That reaches key generation for Ed25519, ECDSA and RSA, key PEM marshal and parse, account key generation, the TLS-ALPN-01 certificate key, and the ECDSA JWS signature.
- **Database drivers:**
  - MySQL: SHA-1 native auth, RSA-OAEP password encryption with SHA-1, and Ed25519 for parsec auth.
  - Postgres (`lib/pq`): MD5 password auth.
  - MSSQL: NTLM MD5.
- **Other:**
  - `coder/websocket` uses SHA-1 in `Accept`.
  - `xorm` `caches.Md5` is reachable through the cache-key code path.

**Unreachable**
- The `minio-go` SSE-C MD5 code, because the app never sets server-side encryption.
- `md5-simd`, which `minio-go` does not call.
- `go-ldap` DIGEST-MD5 bind.
- `go-redis` `NewScript` SHA-1.
- `mrjones/oauth` RSA signer.
- `go-mssqldb` channel-binding MD5.
- `rardecode` SHA-1, because the app never extracts RAR archives.
- `go-mail` DKIM signing.
- `oauth2/jws`.
- The `miekg/dns` DNSSEC code.
- The `go-tpm` RSA-OAEP KEM.
- The `x/crypto/ssh` client-side key exchange and the legacy MD5 fingerprint.
- The `ssh/agent` code.
- The `sshsig` signing code.
- The OpenPGP MDC SHA-1 code, because the app never decrypts messages.
- The `google/uuid` MD5 and SHA-1 constructors, which nothing calls.
- The `x/crypto/ed25519` wrapper, `curve25519` wrapper, and the `nacl` packages. I did not check these in detail.

**Limits**
- I left out bare curve constants such as `elliptic.P256()`. They select a curve but do not perform an operation.
- I did not list the CSR creation calls, which fix no algorithm.
- Reachability is static. Algorithms picked at run time, such as the header-driven `httpsig` verifier and the `certmagic` key type, count as reachable.
- The OpenPGP package has its own `ecdsa`, `ed25519` and similar subpackages. I counted calls into them by algorithm name, not by whether they end in a standard-library call.

```json
{"claims": [
{"component":"github.com/minio/minio-go/v7","file":"utils.go","lines":[646,646],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"github.com/minio/minio-go/v7","file":"checksum.go","lines":[249,249],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/minio/minio-go/v7","file":"checksum.go","lines":[255,255],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"github.com/minio/minio-go/v7","file":"pkg/credentials/file_aws_credentials.go","lines":[279,279],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/minio/minio-go/v7","file":"pkg/encrypt/server-side.go","lines":[158,158],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/minio/minio-go/v7","file":"pkg/encrypt/server-side.go","lines":[169,169],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/minio/md5-simd","file":"md5.go","lines":[42,42],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/pquerna/otp","file":"otp.go","lines":[230,230],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/pquerna/otp","file":"otp.go","lines":[236,236],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"github.com/go-webauthn/webauthn","file":"protocol/webauthncose/webauthncose.go","lines":[86,86],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"github.com/go-webauthn/webauthn","file":"protocol/webauthncose/webauthncose.go","lines":[136,136],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/go-webauthn/webauthn","file":"protocol/webauthncose/webauthncose.go","lines":[178,178],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/go-webauthn/webauthn","file":"protocol/webauthncose/webauthncose.go","lines":[182,182],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/go-webauthn/webauthn","file":"protocol/webauthncose/webauthncose.go","lines":[250,250],"algorithm":"ECDH","what":"key","verdict":"reachable"},
{"component":"github.com/go-webauthn/webauthn","file":"protocol/metadata.go","lines":[265,265],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa.go","lines":[65,65],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa.go","lines":[88,88],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ecdsa.go","lines":[83,83],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ecdsa.go","lines":[111,111],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ed25519.go","lines":[49,49],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ed25519.go","lines":[73,73],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa_pss.go","lines":[103,103],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa_pss.go","lines":[127,127],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/42wim/httpsig","file":"algorithms.go","lines":[243,243],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/42wim/httpsig","file":"algorithms.go","lines":[278,278],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"github.com/42wim/httpsig","file":"algorithms.go","lines":[365,365],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/42wim/httpsig","file":"algorithms.go","lines":[231,231],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/42wim/httpsig","file":"algorithms.go","lines":[269,269],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"github.com/42wim/httpsig","file":"algorithms.go","lines":[338,338],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/key_generation.go","lines":[308,308],"algorithm":"ECDSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/key_generation.go","lines":[314,314],"algorithm":"Ed25519","what":"key-generation","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/key_generation.go","lines":[389,389],"algorithm":"ECDH","what":"key-generation","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/key_generation.go","lines":[391,391],"algorithm":"X25519","what":"key-generation","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/key_generation.go","lines":[424,424],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/packet/signature.go","lines":[1004,1004],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/packet/signature.go","lines":[1016,1016],"algorithm":"DSA","what":"signature","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/packet/signature.go","lines":[1024,1024],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/packet/signature.go","lines":[1046,1046],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/packet/public_key.go","lines":[378,378],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/packet/public_key.go","lines":[1038,1038],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/packet/public_key.go","lines":[1050,1050],"algorithm":"DSA","what":"signature","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/packet/public_key.go","lines":[1056,1056],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/packet/public_key.go","lines":[1068,1068],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/packet/symmetrically_encrypted_mdc.go","lines":[62,62],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/packet/symmetrically_encrypted_mdc.go","lines":[251,251],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/kex.go","lines":[337,337],"algorithm":"ECDH","what":"key-exchange","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"ssh/kex.go","lines":[474,474],"algorithm":"X25519","what":"key-exchange","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"ssh/kex.go","lines":[551,551],"algorithm":"X25519","what":"key-exchange","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"ssh/mlkem.go","lines":[122,122],"algorithm":"X25519","what":"key-exchange","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"ssh/kex.go","lines":[226,226],"algorithm":"ECDH","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/kex.go","lines":[507,507],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/mlkem.go","lines":[65,65],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[613,613],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[680,680],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[726,726],"algorithm":"ECDSA","what":"key","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[735,735],"algorithm":"ECDSA","what":"key","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[776,776],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[846,846],"algorithm":"ECDSA","what":"key","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[923,923],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[965,965],"algorithm":"Ed25519","what":"key","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[1034,1034],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[1226,1226],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[1231,1231],"algorithm":"ECDSA","what":"key","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[1547,1547],"algorithm":"Ed25519","what":"key","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[1572,1572],"algorithm":"ECDSA","what":"key","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[1686,1686],"algorithm":"ECDSA","what":"key","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[1753,1753],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/mac.go","lines":[79,79],"algorithm":"SHA-1","what":"mac","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"ssh/mac.go","lines":[82,82],"algorithm":"SHA-1","what":"mac","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"ssh/mldsa.go","lines":[368,368],"algorithm":"Ed25519","what":"key","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"ssh/mldsa.go","lines":[510,510],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"ssh/mldsa.go","lines":[340,340],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/mldsa.go","lines":[454,454],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/agent/client.go","lines":[607,607],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/agent/server.go","lines":[297,297],"algorithm":"Ed25519","what":"key","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/agent/server.go","lines":[322,322],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"github.com/42wim/sshsig","file":"verify.go","lines":[36,36],"algorithm":"unknown","what":"key","verdict":"reachable"},
{"component":"github.com/42wim/sshsig","file":"sign.go","lines":[148,148],"algorithm":"unknown","what":"key","verdict":"unreachable"},
{"component":"github.com/caddyserver/certmagic","file":"crypto.go","lines":[374,374],"algorithm":"Ed25519","what":"key-generation","verdict":"reachable"},
{"component":"github.com/caddyserver/certmagic","file":"crypto.go","lines":[377,377],"algorithm":"ECDSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/caddyserver/certmagic","file":"crypto.go","lines":[379,379],"algorithm":"ECDSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/caddyserver/certmagic","file":"crypto.go","lines":[381,381],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/caddyserver/certmagic","file":"crypto.go","lines":[383,383],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/caddyserver/certmagic","file":"crypto.go","lines":[385,385],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/caddyserver/certmagic","file":"crypto.go","lines":[53,53],"algorithm":"ECDSA","what":"key","verdict":"reachable"},
{"component":"github.com/caddyserver/certmagic","file":"crypto.go","lines":[59,59],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"github.com/caddyserver/certmagic","file":"crypto.go","lines":[91,91],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"github.com/caddyserver/certmagic","file":"crypto.go","lines":[104,104],"algorithm":"ECDSA","what":"key","verdict":"reachable"},
{"component":"github.com/caddyserver/certmagic","file":"account.go","lines":[105,105],"algorithm":"ECDSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/mholt/acmez/v3","file":"tlsalpn01.go","lines":[67,67],"algorithm":"ECDSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/mholt/acmez/v3","file":"acme/jws.go","lines":[211,211],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql","file":"auth_mysql_native.go","lines":[42,42],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql","file":"auth_sha256.go","lines":[143,144],"algorithm":"RSA","what":"public-key-encryption","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql","file":"auth_parsec.go","lines":[68,68],"algorithm":"Ed25519","what":"key","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql","file":"auth_parsec.go","lines":[74,74],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"github.com/lib/pq","file":"conn.go","lines":[1482,1482],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"github.com/microsoft/go-mssqldb","file":"integratedauth/ntlm/ntlm.go","lines":[200,200],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"github.com/microsoft/go-mssqldb","file":"integratedauth/channel_binding.go","lines":[109,109],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/coder/websocket","file":"accept.go","lines":[392,392],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"xorm.io/xorm","file":"caches/encode.go","lines":[18,18],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"github.com/go-ldap/ldap/v3","file":"bind.go","lines":[455,455],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/redis/go-redis/v9","file":"script.go","lines":[47,47],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/mrjones/oauth","file":"oauth.go","lines":[1160,1160],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/mrjones/oauth","file":"oauth.go","lines":[1188,1188],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/nwaples/rardecode/v2","file":"archive15.go","lines":[91,91],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/wneessen/go-mail","file":"internal/dkim/dkim.go","lines":[383,383],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"github.com/wneessen/go-mail","file":"dkim.go","lines":[101,101],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"golang.org/x/oauth2","file":"jws/jws.go","lines":[160,160],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/oauth2","file":"jws/jws.go","lines":[179,179],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/google/uuid","file":"hash.go","lines":[50,50],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/uuid","file":"hash.go","lines":[58,58],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/miekg/dns","file":"dnssec.go","lines":[441,441],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/miekg/dns","file":"dnssec.go","lines":[455,455],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/miekg/dns","file":"dnssec.go","lines":[466,466],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"github.com/miekg/dns","file":"dnssec_keygen.go","lines":[47,47],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/miekg/dns","file":"dnssec_keygen.go","lines":[61,61],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/miekg/dns","file":"dnssec_keygen.go","lines":[68,68],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/miekg/dns","file":"dnssec_keyscan.go","lines":[140,140],"algorithm":"Ed25519","what":"key","verdict":"unreachable"},
{"component":"github.com/miekg/dns","file":"nsecx.go","lines":[29,29],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/miekg/dns","file":"sig0.go","lines":[171,171],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/miekg/dns","file":"sig0.go","lines":[178,178],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/miekg/dns","file":"sig0.go","lines":[186,186],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"github.com/google/go-tpm","file":"tpm2/labeled_kem_rsa.go","lines":[97,97],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"}
]}
```