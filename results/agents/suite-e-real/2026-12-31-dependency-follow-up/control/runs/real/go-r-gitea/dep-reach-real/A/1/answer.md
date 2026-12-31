The application's entry point reaches 62 of the 111 uses below. The other 49 are in code it never calls. I could not run a call-graph tool. Go isn't installed here, so I read the source and followed imports and calls by hand. Treat the verdicts as careful manual judgement, not a proven call graph.

**What I counted.** I looked for calls to the Go standard library's RSA, DSA, ECDSA, ECDH, Ed25519, X25519, MD5 and SHA-1 packages. I also counted HMAC constructed over SHA-1 or MD5 as a SHA-1 or MD5 use. I skipped bare curve selectors such as `elliptic.P256()` used only in a comparison, and mentions in types, comments or constants.

**Reachable.** The entry point is `main.go`, which runs the Gitea command-line app. It uses these libraries directly:
- **`golang.org/x/crypto/ssh`:** key parsing and generation, key exchange, MACs and the ML-DSA/Ed25519 composite key.
- **`github.com/golang-jwt/jwt/v5`:** JWT signing and verification. `jwt.Parse` picks the method from the token header, so I treated every JWT method as reachable.
- **`github.com/ProtonMail/go-crypto/openpgp`:** key generation, signing and verification.
- **`github.com/go-webauthn/webauthn`:** signature verification.
- **`github.com/42wim/httpsig`:** only RSA and Ed25519 verification, since the app passes only those algorithms.
- **`github.com/caddyserver/certmagic` and `github.com/mholt/acmez/v3`:** key generation and ACME request signing.
- **Database drivers (`mysql`, `pq`):** their authentication handshakes.
- **Storage, auth and transport libraries:** `minio-go`, `go-ntlmssp`, `pquerna/otp` and `coder/websocket`.

**Unreachable.** These sit in code the app never calls or imports:
- **`ssh/agent`:** not called by the app's own code or by anything it uses.
- **Never imported:** `x/crypto/otr`, `nacl`, `ed25519`, `acme`, `autocert`, `pkcs12`, `x509roots`, `x/mod/sumdb/note`, `x/net/websocket`, the go-mssqldb key providers, `miekg/dns` signing and verification, and `prometheus/common/config`.
- **Imported but not called:**
  - httpsig signing and ECDSA verification.
  - JWS signing in `oauth2/jws`.
  - go-mail's DKIM signer.
  - The Digest-MD5 bind in `go-ldap`.
  - Server-side encryption with customer keys in `minio-go`.
  - Key-fingerprint helper `FingerprintLegacyMD5` in `x/crypto/ssh`.
  - The RSA signer in `mrjones/oauth`.
  - The go-redis script hash.
  - The `google/uuid` hash helpers.
  - Webhook validation in go-github.
  - The goth lastfm provider.
  - xorm's `caches.Md5`.
  - The decryption and encryption paths in go-crypto's `encrypted_key.go` and `symmetrically_encrypted_mdc.go`.

**Gaps.**
- **Not covered:** `cloudflare/circl`, `google/go-tpm`, the `go-crypto/openpgp/v2` tree and its post-quantum packages, and the wrapper sub-packages of go-crypto beyond the stdlib calls listed. They are mostly reached only through other dependencies, and I did not trace them.
- **Windows-only code:** I treated go-mssqldb's NTLM code as unreachable because only its Windows build imports it. On a Windows build those uses would become reachable.

```json
{"claims": [
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa.go","lines":[65,65],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa.go","lines":[88,88],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa_pss.go","lines":[103,103],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa_pss.go","lines":[127,127],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ecdsa.go","lines":[83,83],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ecdsa.go","lines":[111,111],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"ed25519.go","lines":[49,49],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"github.com/42wim/httpsig","file":"algorithms.go","lines":[243,243],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/42wim/httpsig","file":"algorithms.go","lines":[278,278],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"github.com/42wim/httpsig","file":"algorithms.go","lines":[365,365],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/42wim/httpsig","file":"algorithms.go","lines":[231,231],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/42wim/httpsig","file":"algorithms.go","lines":[269,269],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"github.com/42wim/httpsig","file":"algorithms.go","lines":[338,338],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/go-webauthn/webauthn","file":"protocol/webauthncose/webauthncose.go","lines":[86,86],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"github.com/go-webauthn/webauthn","file":"protocol/webauthncose/webauthncose.go","lines":[136,136],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/go-webauthn/webauthn","file":"protocol/webauthncose/webauthncose.go","lines":[178,178],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/go-webauthn/webauthn","file":"protocol/webauthncose/webauthncose.go","lines":[182,182],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/go-webauthn/webauthn","file":"protocol/webauthncose/webauthncose.go","lines":[250,250],"algorithm":"ECDH","what":"key","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[613,613],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[680,680],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[726,726],"algorithm":"ECDSA","what":"key","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[776,776],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[923,923],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[1034,1034],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[1572,1572],"algorithm":"ECDSA","what":"key","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[1686,1686],"algorithm":"ECDSA","what":"key","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[1753,1753],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/mldsa.go","lines":[340,340],"algorithm":"Ed25519","what":"key-generation","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"ssh/mldsa.go","lines":[368,368],"algorithm":"Ed25519","what":"key","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"ssh/mldsa.go","lines":[454,454],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"ssh/mldsa.go","lines":[510,510],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"ssh/kex.go","lines":[226,226],"algorithm":"ECDH","what":"key-exchange","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"ssh/kex.go","lines":[337,337],"algorithm":"ECDH","what":"key-exchange","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"ssh/kex.go","lines":[474,474],"algorithm":"X25519","what":"key-exchange","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"ssh/kex.go","lines":[507,507],"algorithm":"X25519","what":"key-exchange","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"ssh/kex.go","lines":[551,551],"algorithm":"X25519","what":"key-exchange","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"ssh/mlkem.go","lines":[65,65],"algorithm":"X25519","what":"key-exchange","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"ssh/mlkem.go","lines":[122,122],"algorithm":"X25519","what":"key-exchange","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"ssh/mac.go","lines":[79,79],"algorithm":"SHA-1","what":"mac","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"ssh/mac.go","lines":[82,82],"algorithm":"SHA-1","what":"mac","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"curve25519/curve25519.go","lines":[39,39],"algorithm":"X25519","what":"key-exchange","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"curve25519/curve25519.go","lines":[78,78],"algorithm":"X25519","what":"key-exchange","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"ssh/agent/server.go","lines":[322,322],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/agent/client.go","lines":[607,607],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/knownhosts/knownhosts.go","lines":[543,543],"algorithm":"SHA-1","what":"mac","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"otr/otr.go","lines":[1086,1086],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"otr/otr.go","lines":[1232,1232],"algorithm":"DSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"otr/otr.go","lines":[1242,1242],"algorithm":"DSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"otr/otr.go","lines":[1278,1278],"algorithm":"DSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"nacl/sign/sign.go","lines":[31,31],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"nacl/sign/sign.go","lines":[44,44],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"nacl/sign/sign.go","lines":[61,61],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"nacl/box/box.go","lines":[92,92],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ed25519/ed25519.go","lines":[65,65],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ed25519/ed25519.go","lines":[71,71],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"acme/autocert/autocert.go","lines":[636,636],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"acme/autocert/autocert.go","lines":[638,638],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"acme/acme.go","lines":[787,787],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"pkcs12/pbkdf.go","lines":[19,19],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"x509roots/nss/parser.go","lines":[99,99],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/key_generation.go","lines":[308,308],"algorithm":"ECDSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/key_generation.go","lines":[314,314],"algorithm":"Ed25519","what":"key-generation","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/key_generation.go","lines":[391,391],"algorithm":"X25519","what":"key-generation","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/key_generation.go","lines":[424,424],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/internal/ecc/generic.go","lines":[79,79],"algorithm":"ECDSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/internal/ecc/generic.go","lines":[125,125],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/internal/ecc/generic.go","lines":[130,130],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/packet/public_key.go","lines":[378,378],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/packet/public_key.go","lines":[1038,1038],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/packet/public_key.go","lines":[1050,1050],"algorithm":"DSA","what":"signature","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/packet/public_key.go","lines":[1068,1068],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/packet/signature.go","lines":[1004,1004],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/packet/signature.go","lines":[1016,1016],"algorithm":"DSA","what":"signature","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/packet/signature.go","lines":[1046,1046],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/packet/private_key.go","lines":[616,616],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/packet/private_key.go","lines":[773,773],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/packet/symmetrically_encrypted_mdc.go","lines":[62,62],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/packet/symmetrically_encrypted_mdc.go","lines":[251,251],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/packet/encrypted_key.go","lines":[471,471],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/packet/encrypted_key.go","lines":[517,517],"algorithm":"ECDH","what":"public-key-encryption","verdict":"unreachable"},
{"component":"github.com/ProtonMail/go-crypto","file":"openpgp/packet/encrypted_key.go","lines":[545,545],"algorithm":"X25519","what":"public-key-encryption","verdict":"unreachable"},
{"component":"github.com/caddyserver/certmagic","file":"account.go","lines":[105,105],"algorithm":"ECDSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/caddyserver/certmagic","file":"crypto.go","lines":[374,374],"algorithm":"Ed25519","what":"key-generation","verdict":"reachable"},
{"component":"github.com/caddyserver/certmagic","file":"crypto.go","lines":[377,377],"algorithm":"ECDSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/caddyserver/certmagic","file":"crypto.go","lines":[379,379],"algorithm":"ECDSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/caddyserver/certmagic","file":"crypto.go","lines":[381,381],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/caddyserver/certmagic","file":"crypto.go","lines":[383,383],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/caddyserver/certmagic","file":"crypto.go","lines":[385,385],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/mholt/acmez/v3","file":"tlsalpn01.go","lines":[67,67],"algorithm":"ECDSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/mholt/acmez/v3","file":"acme/jws.go","lines":[211,211],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql","file":"auth_parsec.go","lines":[68,68],"algorithm":"Ed25519","what":"key","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql","file":"auth_parsec.go","lines":[74,74],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql","file":"auth_mysql_native.go","lines":[42,42],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql","file":"auth_sha256.go","lines":[143,144],"algorithm":"RSA","what":"public-key-encryption","verdict":"reachable"},
{"component":"github.com/lib/pq","file":"conn.go","lines":[1482,1482],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"github.com/Azure/go-ntlmssp","file":"nlmp.go","lines":[52,52],"algorithm":"MD5","what":"mac","verdict":"reachable"},
{"component":"github.com/coder/websocket","file":"accept.go","lines":[392,392],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/pquerna/otp","file":"otp.go","lines":[230,230],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/pquerna/otp","file":"otp.go","lines":[236,236],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"github.com/minio/minio-go/v7","file":"utils.go","lines":[646,646],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"github.com/minio/minio-go/v7","file":"checksum.go","lines":[249,249],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/minio/minio-go/v7","file":"checksum.go","lines":[255,255],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"github.com/minio/minio-go/v7","file":"pkg/credentials/file_aws_credentials.go","lines":[279,279],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/minio/minio-go/v7","file":"pkg/signer/request-signature-v2.go","lines":[77,77],"algorithm":"SHA-1","what":"mac","verdict":"reachable"},
{"component":"github.com/minio/minio-go/v7","file":"pkg/signer/request-signature-v2.go","lines":[107,107],"algorithm":"SHA-1","what":"mac","verdict":"reachable"},
{"component":"github.com/minio/minio-go/v7","file":"pkg/signer/request-signature-v2.go","lines":[146,146],"algorithm":"SHA-1","what":"mac","verdict":"reachable"},
{"component":"github.com/minio/minio-go/v7","file":"pkg/encrypt/server-side.go","lines":[158,158],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/minio/minio-go/v7","file":"pkg/encrypt/server-side.go","lines":[169,169],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/minio/md5-simd","file":"md5.go","lines":[42,42],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"github.com/nwaples/rardecode/v2","file":"archive15.go","lines":[91,91],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/go-ldap/ldap/v3","file":"bind.go","lines":[455,455],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/redis/go-redis/v9","file":"script.go","lines":[47,47],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/uuid","file":"hash.go","lines":[50,50],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/uuid","file":"hash.go","lines":[58,58],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/markbates/goth","file":"providers/lastfm/lastfm.go","lines":[217,217],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/wneessen/go-mail","file":"internal/dkim/dkim.go","lines":[383,383],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"github.com/mrjones/oauth","file":"oauth.go","lines":[1160,1160],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/mrjones/oauth","file":"oauth.go","lines":[1188,1188],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/oauth2","file":"jws/jws.go","lines":[160,160],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/oauth2","file":"jws/jws.go","lines":[179,179],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/net","file":"websocket/hybi.go","lines":[391,391],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/mod","file":"sumdb/note/note.go","lines":[270,270],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/mod","file":"sumdb/note/note.go","lines":[328,328],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/mod","file":"sumdb/note/note.go","lines":[365,365],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/microsoft/go-mssqldb","file":"aecmk/localcert/keyprovider.go","lines":[172,172],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"github.com/microsoft/go-mssqldb","file":"aecmk/localcert/keyprovider.go","lines":[186,186],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/microsoft/go-mssqldb","file":"aecmk/akv/keyprovider.go","lines":[133,133],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"github.com/microsoft/go-mssqldb","file":"internal/github.com/swisscom/mssql-always-encrypted/pkg/alwaysencrypted.go","lines":[26,26],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/microsoft/go-mssqldb","file":"internal/github.com/swisscom/mssql-always-encrypted/pkg/alwaysencrypted.go","lines":[36,36],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"github.com/microsoft/go-mssqldb","file":"integratedauth/ntlm/ntlm.go","lines":[200,200],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/microsoft/go-mssqldb","file":"integratedauth/channel_binding.go","lines":[109,109],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/miekg/dns","file":"dnssec.go","lines":[441,441],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/miekg/dns","file":"dnssec.go","lines":[455,455],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/miekg/dns","file":"dnssec.go","lines":[466,466],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"github.com/miekg/dns","file":"dnssec_keygen.go","lines":[47,47],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/miekg/dns","file":"dnssec_keygen.go","lines":[61,61],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/miekg/dns","file":"dnssec_keygen.go","lines":[68,68],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/miekg/dns","file":"nsecx.go","lines":[29,29],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/miekg/dns","file":"sig0.go","lines":[171,171],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/miekg/dns","file":"sig0.go","lines":[178,178],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/miekg/dns","file":"sig0.go","lines":[186,186],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"github.com/prometheus/common","file":"config/generate.go","lines":[78,78],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/prometheus/common","file":"config/generate.go","lines":[120,120],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/google/go-github/v93","file":"github/messages.go","lines":[178,178],"algorithm":"SHA-1","what":"mac","verdict":"unreachable"},
{"component":"xorm.io/xorm","file":"caches/encode.go","lines":[18,18],"algorithm":"MD5","what":"hash","verdict":"unreachable"}
]}
```