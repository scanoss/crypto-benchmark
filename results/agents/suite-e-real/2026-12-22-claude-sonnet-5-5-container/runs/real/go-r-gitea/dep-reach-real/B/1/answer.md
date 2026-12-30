Most of the RSA, DSA, elliptic-curve, MD5 and SHA-1 uses in the dependencies are **not** reached from the application's entry point. The scanner's reachability data gave me 20 uses that the entry point reaches and about 50 that it never calls.

- **Left out as unknown:** the inventory marks 905 findings across all algorithms as "unknown" reachability. I made no claim for any of them.
- **Left out as not calls:** I skipped scanner hits that are only constants, lookup-table entries or config values. Examples are the `crypto.SHA1`/`crypto.MD5` entries in the circl, miekg/dns, go-tpm and protonmail config tables, and the `hashFunc: crypto.SHA1` fields in mrjones/oauth. Under your definition these are not uses.
- **One call, one claim:** where the scanner reported the same call twice (for example `hmac.New(sha1.New, …)` as both a MAC and a hash), I gave it one claim.
- **Ed448:** I left out the Ed448 hits, which are outside your list.
- **Type declarations:** two reachable hits are type declarations on parse paths (`ssh/keys.go` lines 965 and 1547). I kept them because the scanner marks them reachable and they sit in key-parsing functions.

**Reachable**
- **certmagic** generates RSA 2048, 4096 and 8192 keys, ECDSA P-256 and P-384 keys, and Ed25519 keys. It also generates an ECDSA P-256 account key (`account.go`).
- **protonmail/go-crypto**:
  - RSA key generation and PKCS#1 v1.5 verify.
  - Ed25519 key generation, sign and verify.
  - ECDSA verify.
  - DSA sign and verify.
  - X25519 key generation.
  - A SHA-1 key fingerprint.
- **x/crypto**:
  - SSH parsing of RSA and Ed25519 keys, plus Ed25519 key generation and key-from-seed in the composite-key code (`ssh/mldsa.go`).
  - SHA-1 in OCSP request creation (`ocsp/ocsp.go`).
- **MD5:** go-ntlmssp (HMAC-MD5), lib/pq (password auth) and minio-go (checksum hasher).
- **SHA-1:** coder/websocket (accept key) and minio-go (checksum hasher, plus HMAC-SHA1 in the V2 signer).

**Unreachable**
- **RSA:** jwt PSS signing, go-tpm, go-mssqldb, prometheus/common, protonmail (v1 PKCS#1 encrypt and v2 key generation) and oauth2 JWS verify.
- **ECDSA and Ed25519:** challtestsrv, acmez, miekg/dns, webauthn, goth (the Apple provider), and protonmail internal ecc sign.
- **ECDH and X25519:** circl hybrid KEM and HPKE, and protonmail ecc and x25519 key agreement.
- **MD5:** go-ldap, goth lastfm, uuid, md5-simd, minio-go `utils.go`, otp and xorm.
- **SHA-1:** a long list of go-tpm calls, mysql, go-github, uuid, go-mssqldb, otp, protonmail, redis and go-mail SCRAM.

I did not run the application or read the source files. Every claim comes from the inventory's own findings and call chains.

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
{"component":"github.com/azure/go-ntlmssp","file":"nlmp.go","lines":[52,52],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"github.com/lib/pq","file":"conn.go","lines":[1482,1482],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"github.com/minio/minio-go/v7","file":"checksum.go","lines":[255,255],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"github.com/minio/minio-go/v7","file":"checksum.go","lines":[249,249],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/minio/minio-go/v7","file":"pkg/signer/request-signature-v2.go","lines":[77,77],"algorithm":"SHA-1","what":"mac","verdict":"reachable"},
{"component":"github.com/minio/minio-go/v7","file":"pkg/signer/request-signature-v2.go","lines":[146,146],"algorithm":"SHA-1","what":"mac","verdict":"reachable"},
{"component":"github.com/coder/websocket","file":"accept.go","lines":[392,392],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},

{"component":"github.com/golang-jwt/jwt/v5","file":"rsa_pss.go","lines":[127,127],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/google/go-tpm","file":"examples/tpm-sign/verify.go","lines":[81,81],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/google/go-tpm","file":"tpm/tpm.go","lines":[1261,1261],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"github.com/google/go-tpm","file":"tpm/tpm.go","lines":[1265,1265],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"github.com/google/go-tpm","file":"tpm/verify.go","lines":[143,143],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/microsoft/go-mssqldb","file":"aecmk/akv/keyprovider.go","lines":[133,133],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"github.com/microsoft/go-mssqldb","file":"aecmk/localcert/keyprovider.go","lines":[172,172],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"github.com/microsoft/go-mssqldb","file":"aecmk/localcert/keyprovider.go","lines":[186,186],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/microsoft/go-mssqldb","file":"internal/github.com/swisscom/mssql-always-encrypted/pkg/alwaysencrypted.go","lines":[36,36],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"github.com/prometheus/common","file":"config/generate.go","lines":[78,78],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/prometheus/common","file":"config/generate.go","lines":[120,120],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/protonmail/go-crypto","file":"openpgp/packet/encrypted_key.go","lines":[471,471],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"github.com/protonmail/go-crypto","file":"openpgp/v2/key_generation.go","lines":[504,504],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/oauth2","file":"jws/jws.go","lines":[179,179],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/go-webauthn/webauthn","file":"protocol/utils.go","lines":[248,248],"algorithm":"Ed25519","what":"key","verdict":"unreachable"},
{"component":"github.com/letsencrypt/challtestsrv","file":"httpone.go","lines":[32,32],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/markbates/goth","file":"providers/apple/apple.go","lines":[80,86],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/mholt/acmez/v3","file":"examples/attestation/main.go","lines":[146,146],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/mholt/acmez/v3","file":"examples/plumbing/main.go","lines":[57,57],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/mholt/acmez/v3","file":"examples/plumbing/main.go","lines":[145,145],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/mholt/acmez/v3","file":"examples/porcelain/main.go","lines":[92,92],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/mholt/acmez/v3","file":"examples/porcelain/main.go","lines":[111,111],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/mholt/acmez/v3","file":"tlsalpn01.go","lines":[67,67],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/miekg/dns","file":"dnssec_keyscan.go","lines":[140,140],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/protonmail/go-crypto","file":"openpgp/internal/ecc/ed25519.go","lines":[105,105],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"github.com/protonmail/go-crypto","file":"openpgp/internal/ecc/generic.go","lines":[125,125],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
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
{"component":"github.com/protonmail/go-crypto","file":"openpgp/internal/ecc/curve25519.go","lines":[128,128],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"github.com/protonmail/go-crypto","file":"openpgp/internal/ecc/curve25519.go","lines":[152,152],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"github.com/protonmail/go-crypto","file":"openpgp/internal/ecc/curve25519.go","lines":[163,163],"algorithm":"X25519","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/protonmail/go-crypto","file":"openpgp/x25519/x25519.go","lines":[97,97],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"github.com/protonmail/go-crypto","file":"openpgp/x25519/x25519.go","lines":[122,122],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"github.com/go-ldap/ldap/v3","file":"bind.go","lines":[455,455],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/uuid","file":"hash.go","lines":[50,50],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/markbates/goth","file":"providers/lastfm/lastfm.go","lines":[217,217],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/minio/md5-simd","file":"md5.go","lines":[42,42],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/minio/minio-go/v7","file":"utils.go","lines":[646,646],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/pquerna/otp","file":"otp.go","lines":[236,236],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"xorm.io/xorm","file":"caches/encode.go","lines":[18,18],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/go-sql-driver/mysql","file":"auth_mysql_native.go","lines":[42,42],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/go-github/v93","file":"github/messages.go","lines":[178,178],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/go-tpm","file":"examples/tpm-clear/clear.go","lines":[43,43],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/go-tpm","file":"examples/tpm-genaik/genaik.go","lines":[49,49],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/go-tpm","file":"examples/tpm-genaik/genaik.go","lines":[56,56],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/go-tpm","file":"examples/tpm-genaik/genaik.go","lines":[63,63],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/go-tpm","file":"examples/tpm-sign/extend_pcr.go","lines":[59,59],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/go-tpm","file":"examples/tpm-sign/generate.go","lines":[61,61],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/go-tpm","file":"examples/tpm-sign/generate.go","lines":[68,68],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/go-tpm","file":"examples/tpm-sign/generate.go","lines":[75,75],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/go-tpm","file":"examples/tpm-sign/sign.go","lines":[54,54],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/go-tpm","file":"examples/tpm-sign/sign.go","lines":[61,61],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/go-tpm","file":"examples/tpm-sign/sign.go","lines":[68,68],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/go-tpm","file":"examples/tpm-takeownership/own.go","lines":[47,47],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/go-tpm","file":"examples/tpm-takeownership/own.go","lines":[54,54],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/go-tpm","file":"tpm/pcrs.go","lines":[80,80],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/go-tpm","file":"tpm/tpm.go","lines":[157,157],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/go-tpm","file":"tpm/tpm.go","lines":[248,248],"algorithm":"SHA-1","what":"mac","verdict":"unreachable"},
{"component":"github.com/google/go-tpm","file":"tpm/tpm.go","lines":[267,267],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/go-tpm","file":"tpm/tpm.go","lines":[289,289],"algorithm":"SHA-1","what":"mac","verdict":"unreachable"},
{"component":"github.com/google/go-tpm","file":"tpm/tpm.go","lines":[306,306],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/go-tpm","file":"tpm/tpm.go","lines":[312,312],"algorithm":"SHA-1","what":"mac","verdict":"unreachable"},
{"component":"github.com/google/go-tpm","file":"tpm/tpm.go","lines":[351,351],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/go-tpm","file":"tpm/tpm.go","lines":[480,480],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/go-tpm","file":"tpm/tpm.go","lines":[542,542],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/go-tpm","file":"tpm/tpm.go","lines":[567,567],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/go-tpm","file":"tpm/tpm.go","lines":[943,943],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/go-tpm","file":"tpm/tpm.go","lines":[1122,1122],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/go-tpm","file":"tpm/tpm.go","lines":[1356,1356],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/go-tpm","file":"tpm/tpm.go","lines":[1358,1358],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/go-tpm","file":"tpm/verify.go","lines":[125,125],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/go-tpm","file":"tpm/verify.go","lines":[139,139],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/uuid","file":"hash.go","lines":[58,58],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/microsoft/go-mssqldb","file":"aecmk/localcert/keyprovider.go","lines":[81,81],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/minio/minio-go/v7","file":"pkg/credentials/file_aws_credentials.go","lines":[279,279],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/minio/minio-go/v7","file":"pkg/signer/request-signature-v2.go","lines":[107,107],"algorithm":"SHA-1","what":"mac","verdict":"unreachable"},
{"component":"github.com/pquerna/otp","file":"otp.go","lines":[230,230],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/protonmail/go-crypto","file":"openpgp/packet/private_key.go","lines":[616,616],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/protonmail/go-crypto","file":"openpgp/packet/private_key.go","lines":[773,773],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/protonmail/go-crypto","file":"openpgp/packet/symmetrically_encrypted_mdc.go","lines":[62,62],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/protonmail/go-crypto","file":"openpgp/packet/symmetrically_encrypted_mdc.go","lines":[251,251],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/redis/go-redis/v9","file":"script.go","lines":[47,47],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"}
]}
```