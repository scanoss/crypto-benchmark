Scope note: the scanner could not resolve 905 findings, which it marks "unknown". That includes the main uses in x/crypto ssh, go-jose, golang-jwt, miekg/dns, go-webauthn, httpsig and mysql. I listed only uses with a "reachable" or "unreachable" call-path verdict and did not guess the rest. I also left out constants, lookup tables, type declarations and configuration values, since they are not uses.

**Reachable from the entry point (`app/main.go`)**
- **certmagic:**
  - ECDSA P-256 and P-384 and Ed25519 key generation.
  - RSA 2048, 4096 and 8192 key generation (`crypto.go`).
  - ECDSA P-256 account key (`account.go`).
- **protonmail/go-crypto (OpenPGP):**
  - RSA key generation and PKCS#1 v1.5 verify.
  - Ed25519 and Ed448 keygen, sign and verify.
  - ECDSA verify.
  - DSA sign and verify.
  - X25519 key generation.
  - SHA-1 key fingerprint.
- **x/crypto ssh:** Ed25519 key generation in `mldsa.go`.
- **go-ntlmssp:** HMAC-MD5.
- **lib/pq:** MD5 password hash.
- **minio-go:** MD5 and SHA-1 checksums, and HMAC-SHA1 for signature v2.
- **coder/websocket:** SHA-1 for the handshake accept key.

**Unreachable (no call path from the entry point)**
- **RSA:**
  - jwt PSS sign.
  - go-tpm.
  - go-mssqldb.
  - prometheus/common key generation.
  - oauth2 `jws` verify.
  - protonmail `encrypted_key` encrypt and `v2` key generation.
- **ECDSA and Ed25519:**
  - challtestsrv and acmez key generation.
  - goth Apple sign.
  - protonmail sign paths.
- **ECDH and X25519 (circl and protonmail):** hybrid KEM, HPKE and OpenPGP shared-secret paths.
- **MD5:** go-ldap, uuid, goth lastfm, md5-simd, minio `utils.go`, pquerna/otp and xorm.
- **SHA-1:** mysql native auth, go-tpm, go-mssqldb, uuid, pquerna/otp, protonmail private-key and MDC code, redis scripts, and some minio and go-github code.

```json
{"claims": [
{"component":"github.com/caddyserver/certmagic@v0.25.6","file":"account.go","lines":[105,105],"algorithm":"ECDSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/caddyserver/certmagic@v0.25.6","file":"crypto.go","lines":[374,374],"algorithm":"Ed25519","what":"key-generation","verdict":"reachable"},
{"component":"github.com/caddyserver/certmagic@v0.25.6","file":"crypto.go","lines":[377,377],"algorithm":"ECDSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/caddyserver/certmagic@v0.25.6","file":"crypto.go","lines":[379,379],"algorithm":"ECDSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/caddyserver/certmagic@v0.25.6","file":"crypto.go","lines":[381,381],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/caddyserver/certmagic@v0.25.6","file":"crypto.go","lines":[383,383],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/caddyserver/certmagic@v0.25.6","file":"crypto.go","lines":[385,385],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/protonmail/go-crypto@v1.5.2","file":"openpgp/key_generation.go","lines":[424,424],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/protonmail/go-crypto@v1.5.2","file":"openpgp/packet/public_key.go","lines":[1038,1038],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/protonmail/go-crypto@v1.5.2","file":"openpgp/packet/public_key.go","lines":[1050,1050],"algorithm":"DSA","what":"signature","verdict":"reachable"},
{"component":"github.com/protonmail/go-crypto@v1.5.2","file":"openpgp/packet/signature.go","lines":[1016,1016],"algorithm":"DSA","what":"signature","verdict":"reachable"},
{"component":"github.com/protonmail/go-crypto@v1.5.2","file":"openpgp/ed25519/ed25519.go","lines":[67,67],"algorithm":"Ed25519","what":"key-generation","verdict":"reachable"},
{"component":"github.com/protonmail/go-crypto@v1.5.2","file":"openpgp/ed25519/ed25519.go","lines":[80,80],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"github.com/protonmail/go-crypto@v1.5.2","file":"openpgp/ed25519/ed25519.go","lines":[85,85],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"github.com/protonmail/go-crypto@v1.5.2","file":"openpgp/ed448/ed448.go","lines":[67,67],"algorithm":"Ed448","what":"key-generation","verdict":"reachable"},
{"component":"github.com/protonmail/go-crypto@v1.5.2","file":"openpgp/ed448/ed448.go","lines":[82,82],"algorithm":"Ed448","what":"signature","verdict":"reachable"},
{"component":"github.com/protonmail/go-crypto@v1.5.2","file":"openpgp/ed448/ed448.go","lines":[89,89],"algorithm":"Ed448","what":"signature","verdict":"reachable"},
{"component":"github.com/protonmail/go-crypto@v1.5.2","file":"openpgp/internal/ecc/generic.go","lines":[130,130],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/protonmail/go-crypto@v1.5.2","file":"openpgp/x25519/x25519.go","lines":[76,76],"algorithm":"X25519","what":"key-generation","verdict":"reachable"},
{"component":"github.com/protonmail/go-crypto@v1.5.2","file":"openpgp/packet/public_key.go","lines":[378,378],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"golang.org/x/crypto@v0.62.0","file":"ssh/mldsa.go","lines":[340,340],"algorithm":"Ed25519","what":"key-generation","verdict":"reachable"},
{"component":"golang.org/x/crypto@v0.62.0","file":"ssh/mldsa.go","lines":[368,368],"algorithm":"Ed25519","what":"key-generation","verdict":"reachable"},
{"component":"github.com/azure/go-ntlmssp@v0.1.1","file":"nlmp.go","lines":[52,52],"algorithm":"MD5","what":"mac","verdict":"reachable"},
{"component":"github.com/lib/pq@v1.12.3","file":"conn.go","lines":[1482,1482],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"github.com/minio/minio-go/v7@v7.4.1","file":"checksum.go","lines":[255,255],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"github.com/minio/minio-go/v7@v7.4.1","file":"checksum.go","lines":[249,249],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/minio/minio-go/v7@v7.4.1","file":"pkg/signer/request-signature-v2.go","lines":[77,77],"algorithm":"SHA-1","what":"mac","verdict":"reachable"},
{"component":"github.com/minio/minio-go/v7@v7.4.1","file":"pkg/signer/request-signature-v2.go","lines":[146,146],"algorithm":"SHA-1","what":"mac","verdict":"reachable"},
{"component":"github.com/coder/websocket@v1.8.16","file":"accept.go","lines":[392,392],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.4.0","file":"rsa_pss.go","lines":[127,127],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/google/go-tpm@v0.9.8","file":"examples/tpm-sign/verify.go","lines":[81,81],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/google/go-tpm@v0.9.8","file":"tpm/tpm.go","lines":[1261,1261],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"github.com/google/go-tpm@v0.9.8","file":"tpm/tpm.go","lines":[1265,1265],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"github.com/google/go-tpm@v0.9.8","file":"tpm/verify.go","lines":[143,143],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/microsoft/go-mssqldb@v1.12.0","file":"aecmk/akv/keyprovider.go","lines":[133,133],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"github.com/microsoft/go-mssqldb@v1.12.0","file":"aecmk/localcert/keyprovider.go","lines":[172,172],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"github.com/microsoft/go-mssqldb@v1.12.0","file":"aecmk/localcert/keyprovider.go","lines":[186,186],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/microsoft/go-mssqldb@v1.12.0","file":"internal/github.com/swisscom/mssql-always-encrypted/pkg/alwaysencrypted.go","lines":[36,36],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"github.com/prometheus/common@v0.72.0","file":"config/generate.go","lines":[78,78],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/prometheus/common@v0.72.0","file":"config/generate.go","lines":[120,120],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/protonmail/go-crypto@v1.5.2","file":"openpgp/packet/encrypted_key.go","lines":[471,471],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"github.com/protonmail/go-crypto@v1.5.2","file":"openpgp/v2/key_generation.go","lines":[504,504],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/oauth2@v0.38.0","file":"jws/jws.go","lines":[179,179],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/letsencrypt/challtestsrv@v1.4.2","file":"httpone.go","lines":[32,32],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/markbates/goth@v1.82.0","file":"providers/apple/apple.go","lines":[80,86],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/mholt/acmez/v3@v3.1.7","file":"examples/attestation/main.go","lines":[146,146],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/mholt/acmez/v3@v3.1.7","file":"examples/plumbing/main.go","lines":[57,57],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/mholt/acmez/v3@v3.1.7","file":"examples/plumbing/main.go","lines":[145,145],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/mholt/acmez/v3@v3.1.7","file":"examples/porcelain/main.go","lines":[92,92],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/mholt/acmez/v3@v3.1.7","file":"examples/porcelain/main.go","lines":[111,111],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/mholt/acmez/v3@v3.1.7","file":"tlsalpn01.go","lines":[67,67],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/miekg/dns@v1.1.73","file":"dnssec_keyscan.go","lines":[140,140],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/protonmail/go-crypto@v1.5.2","file":"openpgp/internal/ecc/ed25519.go","lines":[105,105],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"github.com/protonmail/go-crypto@v1.5.2","file":"openpgp/internal/ecc/ed448.go","lines":[101,101],"algorithm":"Ed448","what":"signature","verdict":"unreachable"},
{"component":"github.com/protonmail/go-crypto@v1.5.2","file":"openpgp/internal/ecc/generic.go","lines":[125,125],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/cloudflare/circl@v1.6.3","file":"hpke/shortkem.go","lines":[50,50],"algorithm":"ECDH","what":"key-exchange","verdict":"unreachable"},
{"component":"github.com/cloudflare/circl@v1.6.3","file":"kem/hybrid/ckem.go","lines":[134,134],"algorithm":"ECDH","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/cloudflare/circl@v1.6.3","file":"kem/hybrid/ckem.go","lines":[160,160],"algorithm":"ECDH","what":"key-exchange","verdict":"unreachable"},
{"component":"github.com/cloudflare/circl@v1.6.3","file":"kem/hybrid/ckem.go","lines":[210,210],"algorithm":"ECDH","what":"key","verdict":"unreachable"},
{"component":"github.com/cloudflare/circl@v1.6.3","file":"kem/hybrid/ckem.go","lines":[221,221],"algorithm":"ECDH","what":"key","verdict":"unreachable"},
{"component":"github.com/cloudflare/circl@v1.6.3","file":"hpke/xkem.go","lines":[35,35],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"github.com/cloudflare/circl@v1.6.3","file":"kem/hybrid/xkem.go","lines":[144,144],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"github.com/cloudflare/circl@v1.6.3","file":"kem/xwing/xwing.go","lines":[127,127],"algorithm":"X25519","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/cloudflare/circl@v1.6.3","file":"kem/xwing/xwing.go","lines":[254,254],"algorithm":"X25519","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/cloudflare/circl@v1.6.3","file":"kem/xwing/xwing.go","lines":[258,258],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"github.com/cloudflare/circl@v1.6.3","file":"kem/xwing/xwing.go","lines":[292,292],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"github.com/protonmail/go-crypto@v1.5.2","file":"openpgp/internal/ecc/curve25519.go","lines":[128,128],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"github.com/protonmail/go-crypto@v1.5.2","file":"openpgp/internal/ecc/curve25519.go","lines":[152,152],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"github.com/protonmail/go-crypto@v1.5.2","file":"openpgp/internal/ecc/curve25519.go","lines":[163,163],"algorithm":"X25519","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/protonmail/go-crypto@v1.5.2","file":"openpgp/x25519/x25519.go","lines":[97,97],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"github.com/protonmail/go-crypto@v1.5.2","file":"openpgp/x25519/x25519.go","lines":[122,122],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"github.com/go-ldap/ldap/v3@v3.4.15","file":"bind.go","lines":[455,455],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/uuid@v1.6.0","file":"hash.go","lines":[50,50],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/uuid@v1.6.0","file":"hash.go","lines":[58,58],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/markbates/goth@v1.82.0","file":"providers/lastfm/lastfm.go","lines":[217,217],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/minio/md5-simd@v1.1.2","file":"md5.go","lines":[42,42],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/minio/minio-go/v7@v7.4.1","file":"utils.go","lines":[646,646],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/pquerna/otp@v1.5.0","file":"otp.go","lines":[236,236],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/pquerna/otp@v1.5.0","file":"otp.go","lines":[230,230],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"xorm.io/xorm@v1.4.3","file":"caches/encode.go","lines":[18,18],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/go-sql-driver/mysql@v1.11.0","file":"auth_mysql_native.go","lines":[42,42],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/minio/minio-go/v7@v7.4.1","file":"pkg/credentials/file_aws_credentials.go","lines":[279,279],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/minio/minio-go/v7@v7.4.1","file":"pkg/signer/request-signature-v2.go","lines":[107,107],"algorithm":"SHA-1","what":"mac","verdict":"unreachable"},
{"component":"github.com/protonmail/go-crypto@v1.5.2","file":"openpgp/packet/private_key.go","lines":[616,616],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/protonmail/go-crypto@v1.5.2","file":"openpgp/packet/private_key.go","lines":[773,773],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/protonmail/go-crypto@v1.5.2","file":"openpgp/packet/symmetrically_encrypted_mdc.go","lines":[62,62],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/protonmail/go-crypto@v1.5.2","file":"openpgp/packet/symmetrically_encrypted_mdc.go","lines":[251,251],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/redis/go-redis/v9@v9.24.1","file":"script.go","lines":[47,47],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/go-tpm@v0.9.8","file":"tpm/tpm.go","lines":[157,157],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/go-tpm@v0.9.8","file":"tpm/tpm.go","lines":[248,248],"algorithm":"SHA-1","what":"mac","verdict":"unreachable"},
{"component":"github.com/google/go-tpm@v0.9.8","file":"tpm/tpm.go","lines":[289,289],"algorithm":"SHA-1","what":"mac","verdict":"unreachable"},
{"component":"github.com/google/go-tpm@v0.9.8","file":"tpm/tpm.go","lines":[312,312],"algorithm":"SHA-1","what":"mac","verdict":"unreachable"},
{"component":"github.com/google/go-tpm@v0.9.8","file":"tpm/tpm.go","lines":[1122,1122],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/go-tpm@v0.9.8","file":"tpm/verify.go","lines":[139,139],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/go-tpm@v0.9.8","file":"tpm/pcrs.go","lines":[80,80],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"}
]}
```