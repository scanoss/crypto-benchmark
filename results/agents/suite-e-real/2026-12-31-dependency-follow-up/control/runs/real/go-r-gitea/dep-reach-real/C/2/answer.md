I found 119 uses with a scanner verdict, listed in the block below. The scanner marked a call path as `reachable` for 33 of them and `unreachable` for 86. A further large set came back as `unknown`, meaning the scanner computed no call path. I left those out, because I have not seen a path run or fail for them and won't guess.

I did not open the source or trace calls myself. Each verdict is the inventory's own reachability field.

**Left out of the claims**
- **`unknown` findings:** these include golang-jwt, go-jose, httpsig, miekg/dns, go-webauthn, x/crypto ssh/otr/acme, go-mssqldb, x/mod and go-sql-driver/mysql, and the ECDH findings in x/crypto curve25519 and go-webauthn. A first-order read suggests some may be live, such as ssh signature verification and the JWT and JOSE paths, but the scanner did not confirm them.
- **Declarations and tables:** I excluded type declarations such as `var key *rsa.PublicKey`, and algorithm lookup tables such as `crypto.MD5: {...}`. These are not calls.
- **Collapsed duplicates:** I reported once per line the findings that appeared twice for the same line, such as RSA-OAEP with SHA-1.
- **Out-of-scope algorithms:** Ed448 and other algorithms outside your list are not included.

**Reachable (RSA, DSA, EC, MD5, SHA-1)**
- **certmagic:** RSA key generation (crypto.go 381, 383, 385), ECDSA key generation (account.go 105; crypto.go 377, 379) and Ed25519 key generation (crypto.go 374).
- **ProtonMail go-crypto (OpenPGP):**
  - RSA key generation and PKCS#1 v1.5 verify.
  - DSA sign and verify.
  - ECDSA verify.
  - Ed25519 key generation, sign and verify.
  - X25519 key generation.
  - SHA-1 key fingerprint.
- **x/crypto ssh:** RSA public-key parse, Ed25519 key parsing and composite key generation.
- **MD5:** go-ntlmssp (HMAC-MD5), lib/pq (password auth) and minio-go (checksum).
- **SHA-1:** coder/websocket (accept handshake) and minio-go (checksum and signature v2).

**Unreachable**
- **go-tpm:** the legacy RSA and SHA-1 code and the example programs.
- **go-mssqldb:** the Always Encrypted key providers.
- **circl:** the HPKE, hybrid KEM and X-Wing code, covering X25519 and ECDH.
- **ProtonMail go-crypto (non-reachable parts):** RSA-PKCS1v15 encrypt, the v2 RSA key generation, ECDSA sign, Ed25519 sign, X25519 shared-secret derivation and SHA-1 in the MDC and private-key code.
- **acmez:** the example programs and the TLS-ALPN-01 key generation.
- **Other single uses:** challtestsrv, goth/apple, miekg/dns key scan, prometheus/common, x/oauth2 RSA verify, uuid, xorm, md5-simd, go-ldap, otp, mysql native auth, go-github, and go-mail SCRAM.

```json
{"claims": [
{"component":"github.com/caddyserver/certmagic@v0.25.6","file":"crypto.go","lines":[381,381],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/caddyserver/certmagic@v0.25.6","file":"crypto.go","lines":[383,383],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/caddyserver/certmagic@v0.25.6","file":"crypto.go","lines":[385,385],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/caddyserver/certmagic@v0.25.6","file":"account.go","lines":[105,105],"algorithm":"ECDSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/caddyserver/certmagic@v0.25.6","file":"crypto.go","lines":[377,377],"algorithm":"ECDSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/caddyserver/certmagic@v0.25.6","file":"crypto.go","lines":[379,379],"algorithm":"ECDSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/caddyserver/certmagic@v0.25.6","file":"crypto.go","lines":[374,374],"algorithm":"Ed25519","what":"key-generation","verdict":"reachable"},
{"component":"github.com/protonmail/go-crypto@v1.5.2","file":"openpgp/key_generation.go","lines":[424,424],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/protonmail/go-crypto@v1.5.2","file":"openpgp/packet/public_key.go","lines":[1038,1038],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/protonmail/go-crypto@v1.5.2","file":"openpgp/packet/public_key.go","lines":[1050,1050],"algorithm":"DSA","what":"signature","verdict":"reachable"},
{"component":"github.com/protonmail/go-crypto@v1.5.2","file":"openpgp/packet/signature.go","lines":[1016,1016],"algorithm":"DSA","what":"signature","verdict":"reachable"},
{"component":"github.com/protonmail/go-crypto@v1.5.2","file":"openpgp/internal/ecc/generic.go","lines":[130,130],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/protonmail/go-crypto@v1.5.2","file":"openpgp/ed25519/ed25519.go","lines":[67,67],"algorithm":"Ed25519","what":"key-generation","verdict":"reachable"},
{"component":"github.com/protonmail/go-crypto@v1.5.2","file":"openpgp/ed25519/ed25519.go","lines":[80,80],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"github.com/protonmail/go-crypto@v1.5.2","file":"openpgp/ed25519/ed25519.go","lines":[85,85],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"github.com/protonmail/go-crypto@v1.5.2","file":"openpgp/x25519/x25519.go","lines":[76,76],"algorithm":"X25519","what":"key-generation","verdict":"reachable"},
{"component":"github.com/protonmail/go-crypto@v1.5.2","file":"openpgp/packet/public_key.go","lines":[378,378],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"golang.org/x/crypto@v0.62.0","file":"ssh/keys.go","lines":[537,537],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"golang.org/x/crypto@v0.62.0","file":"ssh/keys.go","lines":[965,965],"algorithm":"Ed25519","what":"key","verdict":"reachable"},
{"component":"golang.org/x/crypto@v0.62.0","file":"ssh/keys.go","lines":[1547,1547],"algorithm":"Ed25519","what":"key","verdict":"reachable"},
{"component":"golang.org/x/crypto@v0.62.0","file":"ssh/mldsa.go","lines":[340,340],"algorithm":"Ed25519","what":"key-generation","verdict":"reachable"},
{"component":"golang.org/x/crypto@v0.62.0","file":"ssh/mldsa.go","lines":[368,368],"algorithm":"Ed25519","what":"key-generation","verdict":"reachable"},
{"component":"github.com/azure/go-ntlmssp@v0.1.1","file":"nlmp.go","lines":[52,52],"algorithm":"MD5","what":"mac","verdict":"reachable"},
{"component":"github.com/lib/pq@v1.12.3","file":"conn.go","lines":[1482,1482],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"github.com/minio/minio-go/v7@v7.4.1","file":"checksum.go","lines":[255,255],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"github.com/minio/minio-go/v7@v7.4.1","file":"checksum.go","lines":[249,249],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/minio/minio-go/v7@v7.4.1","file":"pkg/signer/request-signature-v2.go","lines":[77,77],"algorithm":"SHA-1","what":"mac","verdict":"reachable"},
{"component":"github.com/minio/minio-go/v7@v7.4.1","file":"pkg/signer/request-signature-v2.go","lines":[146,146],"algorithm":"SHA-1","what":"mac","verdict":"reachable"},
{"component":"github.com/coder/websocket@v1.8.16","file":"accept.go","lines":[392,392],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/minio/minio-go/v7@v7.4.1","file":"pkg/signer/request-signature-v2.go","lines":[107,107],"algorithm":"SHA-1","what":"mac","verdict":"unreachable"},
{"component":"github.com/minio/minio-go/v7@v7.4.1","file":"pkg/credentials/file_aws_credentials.go","lines":[279,279],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/minio/minio-go/v7@v7.4.1","file":"utils.go","lines":[646,646],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/minio/md5-simd@v1.1.2","file":"md5.go","lines":[42,42],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/go-ldap/ldap/v3@v3.4.15","file":"bind.go","lines":[455,455],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/uuid@v1.6.0","file":"hash.go","lines":[50,50],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/uuid@v1.6.0","file":"hash.go","lines":[58,58],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/markbates/goth@v1.82.0","file":"providers/lastfm/lastfm.go","lines":[217,217],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/pquerna/otp@v1.5.0","file":"otp.go","lines":[236,236],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/pquerna/otp@v1.5.0","file":"otp.go","lines":[230,230],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"xorm.io/xorm@v1.4.3","file":"caches/encode.go","lines":[18,18],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/markbates/goth@v1.82.0","file":"providers/apple/apple.go","lines":[80,86],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/go-sql-driver/mysql@v1.11.0","file":"auth_mysql_native.go","lines":[42,42],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/go-github/v93@v93.0.0","file":"github/messages.go","lines":[178,178],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/wneessen/go-mail@v0.8.2","file":"smtp/auth_scram.go","lines":[45,45],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/wneessen/go-mail@v0.8.2","file":"smtp/auth_scram.go","lines":[67,67],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.4.0","file":"rsa_pss.go","lines":[127,127],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/oauth2@v0.38.0","file":"jws/jws.go","lines":[179,179],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/prometheus/common@v0.72.0","file":"config/generate.go","lines":[78,78],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/prometheus/common@v0.72.0","file":"config/generate.go","lines":[120,120],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/microsoft/go-mssqldb@v1.12.0","file":"aecmk/akv/keyprovider.go","lines":[133,133],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"github.com/microsoft/go-mssqldb@v1.12.0","file":"aecmk/localcert/keyprovider.go","lines":[172,172],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"github.com/microsoft/go-mssqldb@v1.12.0","file":"aecmk/localcert/keyprovider.go","lines":[186,186],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/microsoft/go-mssqldb@v1.12.0","file":"internal/github.com/swisscom/mssql-always-encrypted/pkg/alwaysencrypted.go","lines":[36,36],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"github.com/protonmail/go-crypto@v1.5.2","file":"openpgp/packet/encrypted_key.go","lines":[471,471],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"github.com/protonmail/go-crypto@v1.5.2","file":"openpgp/v2/key_generation.go","lines":[504,504],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/protonmail/go-crypto@v1.5.2","file":"openpgp/internal/ecc/generic.go","lines":[125,125],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/protonmail/go-crypto@v1.5.2","file":"openpgp/internal/ecc/ed25519.go","lines":[105,105],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"github.com/protonmail/go-crypto@v1.5.2","file":"openpgp/internal/ecc/curve25519.go","lines":[128,128],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"github.com/protonmail/go-crypto@v1.5.2","file":"openpgp/internal/ecc/curve25519.go","lines":[152,152],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"github.com/protonmail/go-crypto@v1.5.2","file":"openpgp/internal/ecc/curve25519.go","lines":[163,163],"algorithm":"X25519","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/protonmail/go-crypto@v1.5.2","file":"openpgp/x25519/x25519.go","lines":[97,97],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"github.com/protonmail/go-crypto@v1.5.2","file":"openpgp/x25519/x25519.go","lines":[122,122],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"github.com/protonmail/go-crypto@v1.5.2","file":"openpgp/packet/private_key.go","lines":[616,616],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/protonmail/go-crypto@v1.5.2","file":"openpgp/packet/private_key.go","lines":[773,773],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/protonmail/go-crypto@v1.5.2","file":"openpgp/packet/symmetrically_encrypted_mdc.go","lines":[62,62],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/protonmail/go-crypto@v1.5.2","file":"openpgp/packet/symmetrically_encrypted_mdc.go","lines":[251,251],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/cloudflare/circl@v1.6.3","file":"hpke/shortkem.go","lines":[50,50],"algorithm":"ECDH","what":"key-exchange","verdict":"unreachable"},
{"component":"github.com/cloudflare/circl@v1.6.3","file":"kem/hybrid/ckem.go","lines":[134,134],"algorithm":"ECDH","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/cloudflare/circl@v1.6.3","file":"kem/hybrid/ckem.go","lines":[138,138],"algorithm":"ECDH","what":"key","verdict":"unreachable"},
{"component":"github.com/cloudflare/circl@v1.6.3","file":"kem/hybrid/ckem.go","lines":[160,160],"algorithm":"ECDH","what":"key-exchange","verdict":"unreachable"},
{"component":"github.com/cloudflare/circl@v1.6.3","file":"kem/hybrid/ckem.go","lines":[210,210],"algorithm":"ECDH","what":"key","verdict":"unreachable"},
{"component":"github.com/cloudflare/circl@v1.6.3","file":"kem/hybrid/ckem.go","lines":[221,221],"algorithm":"ECDH","what":"key","verdict":"unreachable"},
{"component":"github.com/cloudflare/circl@v1.6.3","file":"hpke/xkem.go","lines":[35,35],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"github.com/cloudflare/circl@v1.6.3","file":"kem/hybrid/xkem.go","lines":[144,144],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"github.com/cloudflare/circl@v1.6.3","file":"kem/xwing/xwing.go","lines":[127,127],"algorithm":"X25519","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/cloudflare/circl@v1.6.3","file":"kem/xwing/xwing.go","lines":[254,254],"algorithm":"X25519","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/cloudflare/circl@v1.6.3","file":"kem/xwing/xwing.go","lines":[258,258],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"github.com/cloudflare/circl@v1.6.3","file":"kem/xwing/xwing.go","lines":[292,292],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"github.com/letsencrypt/challtestsrv@v1.4.2","file":"httpone.go","lines":[32,32],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/mholt/acmez/v3@v3.1.7","file":"examples/attestation/main.go","lines":[146,146],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/mholt/acmez/v3@v3.1.7","file":"examples/plumbing/main.go","lines":[57,57],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/mholt/acmez/v3@v3.1.7","file":"examples/plumbing/main.go","lines":[145,145],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/mholt/acmez/v3@v3.1.7","file":"examples/porcelain/main.go","lines":[92,92],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/mholt/acmez/v3@v3.1.7","file":"examples/porcelain/main.go","lines":[111,111],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/mholt/acmez/v3@v3.1.7","file":"tlsalpn01.go","lines":[67,67],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/miekg/dns@v1.1.73","file":"dnssec_keyscan.go","lines":[140,140],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/google/go-tpm@v0.9.8","file":"examples/tpm-sign/verify.go","lines":[81,81],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/google/go-tpm@v0.9.8","file":"tpm/tpm.go","lines":[1261,1261],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"github.com/google/go-tpm@v0.9.8","file":"tpm/tpm.go","lines":[1265,1265],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"github.com/google/go-tpm@v0.9.8","file":"tpm/verify.go","lines":[143,143],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/google/go-tpm@v0.9.8","file":"tpm/pcrs.go","lines":[80,80],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/go-tpm@v0.9.8","file":"tpm/tpm.go","lines":[157,157],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/go-tpm@v0.9.8","file":"tpm/tpm.go","lines":[248,248],"algorithm":"SHA-1","what":"mac","verdict":"unreachable"},
{"component":"github.com/google/go-tpm@v0.9.8","file":"tpm/tpm.go","lines":[267,267],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/go-tpm@v0.9.8","file":"tpm/tpm.go","lines":[289,289],"algorithm":"SHA-1","what":"mac","verdict":"unreachable"},
{"component":"github.com/google/go-tpm@v0.9.8","file":"tpm/tpm.go","lines":[306,306],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/go-tpm@v0.9.8","file":"tpm/tpm.go","lines":[312,312],"algorithm":"SHA-1","what":"mac","verdict":"unreachable"},
{"component":"github.com/google/go-tpm@v0.9.8","file":"tpm/tpm.go","lines":[351,351],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/go-tpm@v0.9.8","file":"tpm/tpm.go","lines":[480,480],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/go-tpm@v0.9.8","file":"tpm/tpm.go","lines":[542,542],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/go-tpm@v0.9.8","file":"tpm/tpm.go","lines":[567,567],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/go-tpm@v0.9.8","file":"tpm/tpm.go","lines":[943,943],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/go-tpm@v0.9.8","file":"tpm/tpm.go","lines":[1122,1122],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/go-tpm@v0.9.8","file":"tpm/tpm.go","lines":[1356,1356],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/go-tpm@v0.9.8","file":"tpm/tpm.go","lines":[1358,1358],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/go-tpm@v0.9.8","file":"tpm/verify.go","lines":[125,125],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/go-tpm@v0.9.8","file":"tpm/verify.go","lines":[139,139],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/go-tpm@v0.9.8","file":"examples/tpm-clear/clear.go","lines":[43,43],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/go-tpm@v0.9.8","file":"examples/tpm-genaik/genaik.go","lines":[49,49],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/go-tpm@v0.9.8","file":"examples/tpm-genaik/genaik.go","lines":[56,56],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/go-tpm@v0.9.8","file":"examples/tpm-genaik/genaik.go","lines":[63,63],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/go-tpm@v0.9.8","file":"examples/tpm-sign/extend_pcr.go","lines":[59,59],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/go-tpm@v0.9.8","file":"examples/tpm-sign/generate.go","lines":[61,61],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/go-tpm@v0.9.8","file":"examples/tpm-sign/generate.go","lines":[68,68],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/go-tpm@v0.9.8","file":"examples/tpm-sign/generate.go","lines":[75,75],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/go-tpm@v0.9.8","file":"examples/tpm-sign/sign.go","lines":[54,54],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/go-tpm@v0.9.8","file":"examples/tpm-sign/sign.go","lines":[61,61],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/go-tpm@v0.9.8","file":"examples/tpm-sign/sign.go","lines":[68,68],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/go-tpm@v0.9.8","file":"examples/tpm-takeownership/own.go","lines":[47,47],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/go-tpm@v0.9.8","file":"examples/tpm-takeownership/own.go","lines":[54,54],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"}
]}
```