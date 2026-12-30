The scanner reports 424 findings as reachable, 727 as unreachable and 905 as unknown. I list the first two groups below and leave out the unknown ones, so this answer is incomplete.

- **Unknown findings:** the scanner returned no call chain for them, and I have no tool that reads source to check. This covers most of httpsig, go-jose, golang-jwt, miekg/dns and mrjones/oauth, and parts of go-webauthn and x/crypto, so I make no claim on them.
- **Coverage:** I read every finding for RSA, MD5, ECDH and X25519. Searching "DSA" also returned the ECDSA and Ed25519 findings, so those are covered too. For SHA-1 I read the reachable and unreachable findings.
- **Truncation:** the DSA, ECDH, X25519 and SHA-1 unreachable lists were cut off. SHA-1 shows 78 findings in total, and some of the rest are probably in the unreachable group. For RSA I read all 62 findings, since the call returned them all.
- **Omitted findings:** I left out findings that only match a constant or map entry, such as `crypto.MD5: true` or the DNSSEC algorithm tables. They are not calls.
- **Missing X25519 findings:** I did not see an unreachable group of X25519 findings in the data that matches the file listing. Some may be missing.

**Reachable**
- **certmagic:** it generates RSA keys (2048, 4096 and 8192 bits), ECDSA P-256 and P-384 keys, and Ed25519 keys, through `ManageAsync`. `x/crypto/ocsp` also uses SHA-1 for OCSP requests.
- **protonmail/go-crypto (OpenPGP):**
  - Key generation: RSA, Ed25519, Ed448 and X25519.
  - Signing: Ed25519, Ed448 and DSA.
  - Verification: RSA, Ed25519, Ed448, ECDSA and DSA.
  - Key fingerprints use SHA-1.
- **Azure/go-ntlmssp:** it computes HMAC-MD5.
- **lib/pq:** it hashes with MD5 for password authentication.
- **minio-go:** it uses MD5 and SHA-1 checksums, and HMAC-SHA1 for V2 request signing.
- **coder/websocket:** it computes the SHA-1 handshake accept hash.
- **x/crypto/ssh:** it parses Ed25519 keys and an RSA public key.
- **mrjones/oauth:** `NewConsumer` sets SHA-1 as the hash function, which is a configuration value rather than a call.

**Unreachable**
- **MD5:** go-ldap bind, google/uuid, goth lastfm, md5-simd, minio utils, pquerna/otp and xorm.
- **SHA-1 and HMAC-SHA1:** go-tpm, go-mssqldb, go-sql-driver/mysql, go-github, google/uuid, go-redis, go-mail SCRAM, minio and pquerna/otp.
- **RSA:**
  - go-mssqldb: OAEP encryption and decryption, and PKCS1v15 signing.
  - go-tpm: OAEP encryption and PKCS1v15 verification.
  - golang-jwt: PSS signing.
  - x/oauth2: PKCS1v15 verification.
  - prometheus/common: key generation.
  - protonmail/go-crypto: PKCS1v15 encryption and v2 key generation.
- **ECDSA and Ed25519:** challtestsrv, acmez examples and tlsalpn01, goth apple, go-webauthn, miekg/dns, and the protonmail internal sign paths.
- **ECDH and X25519:** circl hpke, hybrid KEM and xwing, and the protonmail curve25519 and x25519 code.

```json
{"claims": [
{"component":"github.com/caddyserver/certmagic","file":"crypto.go","lines":[381,381],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/caddyserver/certmagic","file":"crypto.go","lines":[383,383],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/caddyserver/certmagic","file":"crypto.go","lines":[385,385],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/caddyserver/certmagic","file":"account.go","lines":[105,105],"algorithm":"ECDSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/caddyserver/certmagic","file":"crypto.go","lines":[374,374],"algorithm":"Ed25519","what":"key-generation","verdict":"reachable"},
{"component":"github.com/caddyserver/certmagic","file":"crypto.go","lines":[377,377],"algorithm":"ECDSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/caddyserver/certmagic","file":"crypto.go","lines":[379,379],"algorithm":"ECDSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/protonmail/go-crypto","file":"openpgp/key_generation.go","lines":[424,424],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/protonmail/go-crypto","file":"openpgp/packet/public_key.go","lines":[1038,1038],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/protonmail/go-crypto","file":"openpgp/ed25519/ed25519.go","lines":[67,67],"algorithm":"Ed25519","what":"key-generation","verdict":"reachable"},
{"component":"github.com/protonmail/go-crypto","file":"openpgp/ed25519/ed25519.go","lines":[80,80],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"github.com/protonmail/go-crypto","file":"openpgp/ed25519/ed25519.go","lines":[85,85],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"github.com/protonmail/go-crypto","file":"openpgp/internal/ecc/generic.go","lines":[130,130],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/protonmail/go-crypto","file":"openpgp/packet/public_key.go","lines":[1050,1050],"algorithm":"DSA","what":"signature","verdict":"reachable"},
{"component":"github.com/protonmail/go-crypto","file":"openpgp/packet/signature.go","lines":[1016,1016],"algorithm":"DSA","what":"signature","verdict":"reachable"},
{"component":"github.com/protonmail/go-crypto","file":"openpgp/x25519/x25519.go","lines":[76,76],"algorithm":"X25519","what":"key-generation","verdict":"reachable"},
{"component":"github.com/protonmail/go-crypto","file":"openpgp/packet/public_key.go","lines":[378,378],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[537,537],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[965,965],"algorithm":"Ed25519","what":"key","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[1547,1547],"algorithm":"Ed25519","what":"key","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"ssh/mldsa.go","lines":[340,340],"algorithm":"Ed25519","what":"key-generation","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"ssh/mldsa.go","lines":[368,368],"algorithm":"Ed25519","what":"key-generation","verdict":"reachable"},
{"component":"golang.org/x/crypto","file":"ocsp/ocsp.go","lines":[629,629],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/azure/go-ntlmssp","file":"nlmp.go","lines":[52,52],"algorithm":"MD5","what":"mac","verdict":"reachable"},
{"component":"github.com/lib/pq","file":"conn.go","lines":[1482,1482],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"github.com/minio/minio-go/v7","file":"checksum.go","lines":[255,255],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"github.com/minio/minio-go/v7","file":"checksum.go","lines":[249,249],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/minio/minio-go/v7","file":"pkg/signer/request-signature-v2.go","lines":[77,77],"algorithm":"SHA-1","what":"mac","verdict":"reachable"},
{"component":"github.com/minio/minio-go/v7","file":"pkg/signer/request-signature-v2.go","lines":[146,146],"algorithm":"SHA-1","what":"mac","verdict":"reachable"},
{"component":"github.com/coder/websocket","file":"accept.go","lines":[392,392],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/mrjones/oauth","file":"oauth.go","lines":[248,248],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/go-ldap/ldap/v3","file":"bind.go","lines":[455,455],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/uuid","file":"hash.go","lines":[50,50],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/uuid","file":"hash.go","lines":[58,58],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/markbates/goth","file":"providers/lastfm/lastfm.go","lines":[217,217],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/minio/md5-simd","file":"md5.go","lines":[42,42],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/minio/minio-go/v7","file":"utils.go","lines":[646,646],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/pquerna/otp","file":"otp.go","lines":[236,236],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/pquerna/otp","file":"otp.go","lines":[230,230],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"xorm.io/xorm","file":"caches/encode.go","lines":[18,18],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/minio/minio-go/v7","file":"pkg/credentials/file_aws_credentials.go","lines":[279,279],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/minio/minio-go/v7","file":"pkg/signer/request-signature-v2.go","lines":[107,107],"algorithm":"SHA-1","what":"mac","verdict":"unreachable"},
{"component":"github.com/go-sql-driver/mysql","file":"auth_mysql_native.go","lines":[42,42],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/go-github/v93","file":"github/messages.go","lines":[178,178],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/redis/go-redis/v9","file":"script.go","lines":[47,47],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/wneessen/go-mail","file":"smtp/auth_scram.go","lines":[45,45],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/wneessen/go-mail","file":"smtp/auth_scram.go","lines":[67,67],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/microsoft/go-mssqldb","file":"aecmk/akv/keyprovider.go","lines":[133,133],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"github.com/microsoft/go-mssqldb","file":"aecmk/localcert/keyprovider.go","lines":[172,172],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"github.com/microsoft/go-mssqldb","file":"aecmk/localcert/keyprovider.go","lines":[186,186],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/microsoft/go-mssqldb","file":"internal/github.com/swisscom/mssql-always-encrypted/pkg/alwaysencrypted.go","lines":[36,36],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"github.com/microsoft/go-mssqldb","file":"aecmk/localcert/keyprovider.go","lines":[81,81],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/go-tpm","file":"examples/tpm-sign/verify.go","lines":[81,81],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/google/go-tpm","file":"tpm/tpm.go","lines":[1261,1261],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"github.com/google/go-tpm","file":"tpm/tpm.go","lines":[1265,1265],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"github.com/google/go-tpm","file":"tpm/verify.go","lines":[143,143],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/google/go-tpm","file":"tpm/tpm.go","lines":[157,157],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/go-tpm","file":"tpm/tpm.go","lines":[248,248],"algorithm":"SHA-1","what":"mac","verdict":"unreachable"},
{"component":"github.com/google/go-tpm","file":"tpm/tpm.go","lines":[289,289],"algorithm":"SHA-1","what":"mac","verdict":"unreachable"},
{"component":"github.com/google/go-tpm","file":"tpm/tpm.go","lines":[312,312],"algorithm":"SHA-1","what":"mac","verdict":"unreachable"},
{"component":"github.com/google/go-tpm","file":"tpm/pcrs.go","lines":[80,80],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5","file":"rsa_pss.go","lines":[127,127],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/oauth2","file":"jws/jws.go","lines":[179,179],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/prometheus/common","file":"config/generate.go","lines":[78,78],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/prometheus/common","file":"config/generate.go","lines":[120,120],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/protonmail/go-crypto","file":"openpgp/packet/encrypted_key.go","lines":[471,471],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"github.com/protonmail/go-crypto","file":"openpgp/v2/key_generation.go","lines":[504,504],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/protonmail/go-crypto","file":"openpgp/internal/ecc/ed25519.go","lines":[105,105],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"github.com/protonmail/go-crypto","file":"openpgp/internal/ecc/ed448.go","lines":[101,101],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"github.com/protonmail/go-crypto","file":"openpgp/internal/ecc/generic.go","lines":[125,125],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/protonmail/go-crypto","file":"openpgp/packet/private_key.go","lines":[616,616],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/protonmail/go-crypto","file":"openpgp/packet/private_key.go","lines":[773,773],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/protonmail/go-crypto","file":"openpgp/packet/symmetrically_encrypted_mdc.go","lines":[62,62],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/protonmail/go-crypto","file":"openpgp/packet/symmetrically_encrypted_mdc.go","lines":[251,251],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/protonmail/go-crypto","file":"openpgp/internal/ecc/curve25519.go","lines":[128,128],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"github.com/protonmail/go-crypto","file":"openpgp/internal/ecc/curve25519.go","lines":[152,152],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"github.com/protonmail/go-crypto","file":"openpgp/internal/ecc/curve25519.go","lines":[163,163],"algorithm":"X25519","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/protonmail/go-crypto","file":"openpgp/x25519/x25519.go","lines":[97,97],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"github.com/protonmail/go-crypto","file":"openpgp/x25519/x25519.go","lines":[122,122],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"github.com/cloudflare/circl","file":"hpke/shortkem.go","lines":[50,50],"algorithm":"ECDH","what":"key-exchange","verdict":"unreachable"},
{"component":"github.com/cloudflare/circl","file":"kem/hybrid/ckem.go","lines":[134,134],"algorithm":"ECDH","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/cloudflare/circl","file":"kem/hybrid/ckem.go","lines":[160,160],"algorithm":"ECDH","what":"key-exchange","verdict":"unreachable"},
{"component":"github.com/cloudflare/circl","file":"kem/hybrid/ckem.go","lines":[210,210],"algorithm":"ECDH","what":"key","verdict":"unreachable"},
{"component":"github.com/cloudflare/circl","file":"kem/hybrid/ckem.go","lines":[221,221],"algorithm":"ECDH","what":"key","verdict":"unreachable"},
{"component":"github.com/cloudflare/circl","file":"hpke/xkem.go","lines":[35,35],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"github.com/cloudflare/circl","file":"kem/hybrid/xkem.go","lines":[144,144],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"github.com/cloudflare/circl","file":"kem/xwing/xwing.go","lines":[127,127],"algorithm":"X25519","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/cloudflare/circl","file":"kem/xwing/xwing.go","lines":[254,254],"algorithm":"X25519","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/cloudflare/circl","file":"kem/xwing/xwing.go","lines":[258,258],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"github.com/cloudflare/circl","file":"kem/xwing/xwing.go","lines":[292,292],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"github.com/letsencrypt/challtestsrv","file":"httpone.go","lines":[32,32],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/mholt/acmez/v3","file":"examples/attestation/main.go","lines":[146,146],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/mholt/acmez/v3","file":"examples/plumbing/main.go","lines":[57,57],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/mholt/acmez/v3","file":"examples/plumbing/main.go","lines":[145,145],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/mholt/acmez/v3","file":"examples/porcelain/main.go","lines":[92,92],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/mholt/acmez/v3","file":"examples/porcelain/main.go","lines":[111,111],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/mholt/acmez/v3","file":"tlsalpn01.go","lines":[67,67],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/miekg/dns","file":"dnssec_keyscan.go","lines":[140,140],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/go-webauthn/webauthn","file":"protocol/utils.go","lines":[248,248],"algorithm":"Ed25519","what":"key","verdict":"unreachable"},
{"component":"github.com/markbates/goth","file":"providers/apple/apple.go","lines":[80,86],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"}
]}
```