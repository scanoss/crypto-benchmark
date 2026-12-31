Nothing here was run: there is no Go toolchain in this environment, so I built the dependency graph from imports and read call sites in the source. I judged function-level reachability from the app's call sites, plus the scanner's reachability flags where it had them. The scanner's "unknown" cases are my judgement, not a traced call path, and the list is not exhaustive.

**Reachable**
- **x/crypto/ssh:** `gossh.NewServerConn` is the entry point.
  - The server handshake reaches ECDH P-curve key exchange and X25519 key exchange (`kex.go`).
  - It also reaches the X25519 half of the ML-KEM hybrid exchange (`mlkem.go`).
  - Host-key and client-key parsing and verification reach RSA, ECDSA and Ed25519 (`keys.go`).
  - `mldsa.go` calls Ed25519 as the classical half of the hybrid.
- **golang-jwt:** the OAuth2 provider's signing keys use RS*, ES* and EdDSA, for both sign and verify. RSA-PSS is never used.
- **go-webauthn:** the registration and login handlers reach COSE verification for Ed25519, ECDSA and RSA, plus ECDH P-256 key parsing.
- **42wim/httpsig:** the app only creates a verifier, in `doVerify`, and calls it for Ed25519 and RSA keys. The signing functions and ECDSA verify are never called.
- **ProtonMail go-crypto:** key generation, signature verification, signing and the SHA-1 fingerprint are reachable. I did not trace the signing and key-generation paths for ECDSA, Ed25519 and DSA through the call graph. I included them because they sit in the same functions or dispatch tables as scanner-reachable uses.
- **certmagic and acmez:** reached from `web_acme.go` (ACME) for key generation and the JWS signature.
- **Database and misc drivers:**
  - The mysql, postgres (lib/pq) and mssql drivers register through the app's `models/db/engine.go`.
  - TOTP in pquerna/otp uses SHA-1.
  - minio uses MD5 and SHA-1 and an HMAC-SHA1 signer; coder/websocket uses SHA-1; goth's lastfm provider uses MD5; go-ntlmssp uses HMAC-MD5.
  - mssql NTLM MD5 and mysql parsec are my call; the scanner had no result for them.

**Unreachable** (the package is absent from the app's import graph, or no call path from the app reaches the function)
- **miekg/dns:** DNSSEC, SIG(0) and NSEC3 are never called.
- **go-tpm, mssql Always Encrypted key providers:** neither is imported.
- **prometheus/common config generate:** not imported.
- **jwt RSA-PSS, x/oauth2 `jws`:** not called.
- **mrjones/oauth RSA signer, go-mail DKIM:** not called.
- **mysql native-password SHA-1:** the scanner marks it unreachable, though it sits in the same driver as the reachable mysql auth paths.
- **ldap DIGEST-MD5, uuid v3 and v5, xorm cache MD5, rardecode, go-redis script SHA-1:** none is called.
- **autocert, ssh legacy MD5 fingerprint, `x/crypto/ed25519` Sign:** none is called.
- **ProtonMail:** `openpgp/v2`, RSA public-key encryption, and the SHA-1 MDC and private-key checksums are never called.

```json
{"claims": [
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
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[965,965],"algorithm":"Ed25519","what":"key","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[1547,1547],"algorithm":"Ed25519","what":"key","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"ssh/mldsa.go","lines":[340,340],"algorithm":"Ed25519","what":"key-generation","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"ssh/mldsa.go","lines":[368,368],"algorithm":"Ed25519","what":"key","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"ssh/mldsa.go","lines":[454,454],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"ssh/mldsa.go","lines":[510,510],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[1753,1753],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"curve25519/curve25519.go","lines":[78,78],"algorithm":"X25519","what":"key-exchange","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"ed25519/ed25519.go","lines":[71,71],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"ed25519/ed25519.go","lines":[65,65],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"acme/autocert/autocert.go","lines":[636,636],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"acme/autocert/autocert.go","lines":[638,638],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"otr/otr.go","lines":[1232,1232],"algorithm":"DSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"otr/otr.go","lines":[1242,1242],"algorithm":"DSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"otr/otr.go","lines":[1278,1278],"algorithm":"DSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"nacl/box/box.go","lines":[92,92],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"nacl/sign/sign.go","lines":[44,44],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa.go","lines":[65,65],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa.go","lines":[88,88],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ecdsa.go","lines":[83,83],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ecdsa.go","lines":[111,111],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ed25519.go","lines":[49,49],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa_pss.go","lines":[103,103],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa_pss.go","lines":[127,127],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/go-webauthn/webauthn","file":"protocol/webauthncose/webauthncose.go","lines":[86,86],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"github.com/go-webauthn/webauthn","file":"protocol/webauthncose/webauthncose.go","lines":[136,136],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/go-webauthn/webauthn","file":"protocol/webauthncose/webauthncose.go","lines":[178,178],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/go-webauthn/webauthn","file":"protocol/webauthncose/webauthncose.go","lines":[182,182],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/go-webauthn/webauthn","file":"protocol/webauthncose/webauthncose.go","lines":[250,250],"algorithm":"ECDH","what":"key","verdict":"reachable"},
{"component":"github.com/go-webauthn/webauthn","file":"protocol/metadata.go","lines":[265,265],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/42wim/httpsig","file":"algorithms.go","lines":[243,243],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/42wim/httpsig","file":"algorithms.go","lines":[278,278],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"github.com/42wim/httpsig","file":"algorithms.go","lines":[231,231],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/42wim/httpsig","file":"algorithms.go","lines":[269,269],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"github.com/42wim/httpsig","file":"algorithms.go","lines":[338,338],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/42wim/httpsig","file":"algorithms.go","lines":[365,365],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/caddyserver/certmagic","file":"account.go","lines":[105,105],"algorithm":"ECDSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/caddyserver/certmagic","file":"crypto.go","lines":[374,374],"algorithm":"Ed25519","what":"key-generation","verdict":"reachable"},
{"component":"github.com/caddyserver/certmagic","file":"crypto.go","lines":[377,377],"algorithm":"ECDSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/caddyserver/certmagic","file":"crypto.go","lines":[379,379],"algorithm":"ECDSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/caddyserver/certmagic","file":"crypto.go","lines":[381,381],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/caddyserver/certmagic","file":"crypto.go","lines":[383,383],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/caddyserver/certmagic","file":"crypto.go","lines":[385,385],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/mholt/acmez/v3","file":"tlsalpn01.go","lines":[67,67],"algorithm":"ECDSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/mholt/acmez/v3","file":"acme/jws.go","lines":[211,211],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/key_generation.go","lines":[424,424],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/key_generation.go","lines":[308,308],"algorithm":"ECDSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/key_generation.go","lines":[314,314],"algorithm":"Ed25519","what":"key-generation","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/packet/public_key.go","lines":[1038,1038],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/packet/public_key.go","lines":[1050,1050],"algorithm":"DSA","what":"signature","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/packet/public_key.go","lines":[1056,1056],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/packet/public_key.go","lines":[1068,1068],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/packet/public_key.go","lines":[378,378],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/packet/signature.go","lines":[1016,1016],"algorithm":"DSA","what":"signature","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/packet/signature.go","lines":[1024,1024],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/packet/signature.go","lines":[1046,1046],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/internal/ecc/generic.go","lines":[125,125],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/internal/ecc/generic.go","lines":[130,130],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/ed25519/ed25519.go","lines":[67,67],"algorithm":"Ed25519","what":"key-generation","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/ed25519/ed25519.go","lines":[80,80],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/ed25519/ed25519.go","lines":[85,85],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/internal/ecc/generic.go","lines":[79,79],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/packet/encrypted_key.go","lines":[471,471],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/packet/symmetrically_encrypted_mdc.go","lines":[62,62],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/packet/symmetrically_encrypted_mdc.go","lines":[251,251],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/packet/private_key.go","lines":[616,616],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/packet/private_key.go","lines":[773,773],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/v2/key_generation.go","lines":[504,504],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/go-sql-driver/mysql","file":"auth_sha256.go","lines":[143,144],"algorithm":"RSA","what":"public-key-encryption","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql","file":"auth_sha256.go","lines":[143,143],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql","file":"auth_parsec.go","lines":[74,74],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql","file":"auth_mysql_native.go","lines":[42,42],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/lib/pq","file":"conn.go","lines":[1482,1482],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"github.com/Azure/go-ntlmssp","file":"nlmp.go","lines":[52,52],"algorithm":"MD5","what":"mac","verdict":"reachable"},
{"component":"github.com/microsoft/go-mssqldb","file":"integratedauth/ntlm/ntlm.go","lines":[200,200],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"github.com/microsoft/go-mssqldb","file":"integratedauth/channel_binding.go","lines":[109,109],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"github.com/microsoft/go-mssqldb","file":"aecmk/localcert/keyprovider.go","lines":[172,172],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"github.com/microsoft/go-mssqldb","file":"aecmk/localcert/keyprovider.go","lines":[186,186],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/microsoft/go-mssqldb","file":"aecmk/akv/keyprovider.go","lines":[133,133],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"github.com/microsoft/go-mssqldb","file":"internal/github.com/swisscom/mssql-always-encrypted/pkg/alwaysencrypted.go","lines":[26,26],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/microsoft/go-mssqldb","file":"internal/github.com/swisscom/mssql-always-encrypted/pkg/alwaysencrypted.go","lines":[36,36],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"github.com/pquerna/otp","file":"otp.go","lines":[230,230],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/pquerna/otp","file":"otp.go","lines":[236,236],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"github.com/minio/minio-go/v7","file":"checksum.go","lines":[249,249],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/minio/minio-go/v7","file":"checksum.go","lines":[255,255],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"github.com/minio/minio-go/v7","file":"pkg/signer/request-signature-v2.go","lines":[77,77],"algorithm":"SHA-1","what":"mac","verdict":"reachable"},
{"component":"github.com/minio/minio-go/v7","file":"pkg/signer/request-signature-v2.go","lines":[146,146],"algorithm":"SHA-1","what":"mac","verdict":"reachable"},
{"component":"github.com/minio/minio-go/v7","file":"pkg/encrypt/server-side.go","lines":[158,158],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/minio/minio-go/v7","file":"pkg/encrypt/server-side.go","lines":[169,169],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/minio/minio-go/v7","file":"pkg/credentials/file_aws_credentials.go","lines":[279,279],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/coder/websocket","file":"accept.go","lines":[392,392],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/markbates/goth","file":"providers/lastfm/lastfm.go","lines":[217,217],"algorithm":"MD5","what":"hash","verdict":"reachable"},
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
{"component":"github.com/mrjones/oauth","file":"oauth.go","lines":[1160,1160],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/mrjones/oauth","file":"oauth.go","lines":[1188,1188],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/go-ldap/ldap/v3","file":"bind.go","lines":[455,455],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/uuid","file":"hash.go","lines":[50,50],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/uuid","file":"hash.go","lines":[58,58],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/wneessen/go-mail","file":"internal/dkim/dkim.go","lines":[383,383],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"github.com/nwaples/rardecode/v2","file":"archive15.go","lines":[91,91],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/redis/go-redis/v9","file":"script.go","lines":[47,47],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"xorm.io/xorm","file":"caches/encode.go","lines":[18,18],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/oauth2","file":"jws/jws.go","lines":[160,160],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/oauth2","file":"jws/jws.go","lines":[179,179],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/net","file":"websocket/hybi.go","lines":[391,391],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/prometheus/common","file":"config/generate.go","lines":[78,78],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/prometheus/common","file":"config/generate.go","lines":[120,120],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/google/go-tpm","file":"tpm/verify.go","lines":[143,143],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/google/go-tpm","file":"tpm/tpm.go","lines":[1261,1261],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"github.com/google/go-tpm","file":"tpm/tpm.go","lines":[1265,1265],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"}
]}
```