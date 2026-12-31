I traced reachability by checking which dependency packages the app imports. Where the scanner's inventory had a reachable or unreachable label, I used that. This is a partial answer. I did not trace call paths function by function, so the uses I judged myself carry less certainty than the inventory's labels. I also left out several uses I couldn't settle:
- the ed448 and x448 calls in `protonmail/go-crypto`;
- the sha1 calls in the private-key and encrypted-message code;
- `go-webauthn` `metadata.go` line 265;
- `rardecode` `archive15.go`.

Go isn't installed here, so I couldn't build a real call graph.

**Reachable**
- **`x/crypto/ssh`:**
  - **SSH key exchange:** ECDH with curve25519 and the NIST curves, plus the X25519 part of the ML-KEM hybrid.
  - **Host and user keys:** RSA, ECDSA and Ed25519 verification.
  - **OCSP:** one SHA-1 use.
- **`protonmail/go-crypto`:** OpenPGP signature verification (RSA, DSA, ECDSA, Ed25519) and key generation. The public-key code also uses SHA-1.
- **`golang-jwt`:** RSA, ECDSA and Ed25519 signing and verification.
- **`go-webauthn`:** RSA, ECDSA and Ed25519 verification.
- **`httpsig`:** verification only (RSA, ECDSA, Ed25519).
- **`certmagic`:** RSA, ECDSA and Ed25519 key generation. `acmez` ECDSA signing for ACME.
- **`go-sql-driver/mysql`:** RSA-OAEP with SHA-1 in the `sha256` auth plugin, and Ed25519 in the `parsec` plugin.
- **Hash-only uses:**
  - SHA-1: `coder/websocket`, the `minio-go` checksum and v2 signer, `mrjones/oauth` HMAC, and `pquerna/otp` HMAC.
  - MD5: `lib/pq`, `go-ntlmssp` and the `minio-go` checksum.
  - Other: `go-redis` `script.go` SHA-1, which I marked reachable on judgment, not an inventory label.

**Unreachable**
- **`jwt` RSA-PSS:** the sign and verify calls.
- **`oauth2/jws`:** RSA verify.
- **`mrjones/oauth`:** the RSA sign and verify. The app only builds an HMAC consumer. I decided this by reading the code, not from the inventory.
- **`miekg/dns`:** all DNSSEC and SIG(0) code.
- **`protonmail/go-crypto`:** ECDSA and Ed25519 signing.
- **`go-tpm`:** only RSA-OAEP, via `tpm2/labeled_kem_rsa.go`. The inventory marks its examples and `tpm/tpm.go` unreachable.
- **`go-mssqldb`, `prometheus/common` and `go-mail` DKIM:** unreachable by inventory label or by my judgment.
- **Hash uses:**
  - MD5: `ldap` bind, `uuid`, `xorm` and `minio` `utils.go`.
  - SHA-1: `uuid` and `mysql` native auth.

```json
{"claims": [
{"component":"github.com/coder/websocket@v1.8.16","file":"accept.go","lines":[392,392],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/minio/minio-go/v7@v7.4.1","file":"checksum.go","lines":[249,249],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/minio/minio-go/v7@v7.4.1","file":"checksum.go","lines":[255,255],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"github.com/minio/minio-go/v7@v7.4.1","file":"pkg/signer/request-signature-v2.go","lines":[77,77],"algorithm":"SHA-1","what":"mac","verdict":"reachable"},
{"component":"github.com/minio/minio-go/v7@v7.4.1","file":"pkg/signer/request-signature-v2.go","lines":[146,146],"algorithm":"SHA-1","what":"mac","verdict":"reachable"},
{"component":"github.com/minio/minio-go/v7@v7.4.1","file":"utils.go","lines":[646,646],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/mrjones/oauth@v0.0.0-20190623134757-126b35219450","file":"oauth.go","lines":[248,248],"algorithm":"SHA-1","what":"mac","verdict":"reachable"},
{"component":"github.com/mrjones/oauth@v0.0.0-20190623134757-126b35219450","file":"oauth.go","lines":[1160,1160],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/mrjones/oauth@v0.0.0-20190623134757-126b35219450","file":"oauth.go","lines":[1188,1188],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/ProtonMail/go-crypto@v1.5.2","file":"openpgp/packet/public_key.go","lines":[378,378],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto@v1.5.2","file":"openpgp/packet/public_key.go","lines":[1038,1038],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto@v1.5.2","file":"openpgp/packet/public_key.go","lines":[1050,1050],"algorithm":"DSA","what":"signature","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto@v1.5.2","file":"openpgp/packet/public_key.go","lines":[1056,1056],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto@v1.5.2","file":"openpgp/packet/public_key.go","lines":[1068,1068],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto@v1.5.2","file":"openpgp/internal/ecc/generic.go","lines":[130,130],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto@v1.5.2","file":"openpgp/internal/ecc/generic.go","lines":[125,125],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/ProtonMail/go-crypto@v1.5.2","file":"openpgp/internal/ecc/ed25519.go","lines":[105,105],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"github.com/ProtonMail/go-crypto@v1.5.2","file":"openpgp/key_generation.go","lines":[424,424],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto@v1.5.2","file":"openpgp/key_generation.go","lines":[308,308],"algorithm":"ECDSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto@v1.5.2","file":"openpgp/key_generation.go","lines":[314,314],"algorithm":"Ed25519","what":"key-generation","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto@v1.5.2","file":"openpgp/key_generation.go","lines":[389,389],"algorithm":"ECDH","what":"key-generation","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto@v1.5.2","file":"openpgp/key_generation.go","lines":[391,391],"algorithm":"X25519","what":"key-generation","verdict":"reachable"},
{"component":"github.com/ProtonMail/go-crypto@v1.5.2","file":"openpgp/packet/encrypted_key.go","lines":[471,471],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"github.com/ProtonMail/go-crypto@v1.5.2","file":"openpgp/v2/key_generation.go","lines":[504,504],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/ProtonMail/go-crypto@v1.5.2","file":"openpgp/packet/signature.go","lines":[1046,1046],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto@v0.62.0","file":"ocsp/ocsp.go","lines":[629,629],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"golang.org/x/crypto@v0.62.0","file":"ssh/keys.go","lines":[613,613],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"golang.org/x/crypto@v0.62.0","file":"ssh/keys.go","lines":[680,680],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"golang.org/x/crypto@v0.62.0","file":"ssh/keys.go","lines":[776,776],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"golang.org/x/crypto@v0.62.0","file":"ssh/keys.go","lines":[923,923],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"golang.org/x/crypto@v0.62.0","file":"ssh/keys.go","lines":[1034,1034],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"golang.org/x/crypto@v0.62.0","file":"ssh/kex.go","lines":[226,226],"algorithm":"ECDH","what":"key-exchange","verdict":"reachable"},
{"component":"golang.org/x/crypto@v0.62.0","file":"ssh/kex.go","lines":[337,337],"algorithm":"ECDH","what":"key-exchange","verdict":"reachable"},
{"component":"golang.org/x/crypto@v0.62.0","file":"ssh/kex.go","lines":[474,474],"algorithm":"X25519","what":"key-exchange","verdict":"reachable"},
{"component":"golang.org/x/crypto@v0.62.0","file":"ssh/kex.go","lines":[507,507],"algorithm":"X25519","what":"key-exchange","verdict":"reachable"},
{"component":"golang.org/x/crypto@v0.62.0","file":"ssh/kex.go","lines":[551,551],"algorithm":"X25519","what":"key-exchange","verdict":"reachable"},
{"component":"golang.org/x/crypto@v0.62.0","file":"ssh/mlkem.go","lines":[65,65],"algorithm":"X25519","what":"key-exchange","verdict":"reachable"},
{"component":"golang.org/x/crypto@v0.62.0","file":"ssh/mlkem.go","lines":[122,122],"algorithm":"X25519","what":"key-exchange","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.4.0","file":"rsa.go","lines":[65,65],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.4.0","file":"rsa.go","lines":[88,88],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.4.0","file":"ecdsa.go","lines":[83,83],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.4.0","file":"ecdsa.go","lines":[111,111],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.4.0","file":"ed25519.go","lines":[49,49],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.4.0","file":"rsa_pss.go","lines":[103,103],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/golang-jwt/jwt/v5@v5.4.0","file":"rsa_pss.go","lines":[127,127],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/go-webauthn/webauthn@v0.18.2","file":"protocol/webauthncose/webauthncose.go","lines":[86,86],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"github.com/go-webauthn/webauthn@v0.18.2","file":"protocol/webauthncose/webauthncose.go","lines":[136,136],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/go-webauthn/webauthn@v0.18.2","file":"protocol/webauthncose/webauthncose.go","lines":[178,178],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/go-webauthn/webauthn@v0.18.2","file":"protocol/webauthncose/webauthncose.go","lines":[182,182],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/42wim/httpsig@v1.3.0","file":"algorithms.go","lines":[243,243],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"github.com/42wim/httpsig@v1.3.0","file":"algorithms.go","lines":[278,278],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"github.com/42wim/httpsig@v1.3.0","file":"algorithms.go","lines":[365,365],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/42wim/httpsig@v1.3.0","file":"algorithms.go","lines":[231,231],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/42wim/httpsig@v1.3.0","file":"algorithms.go","lines":[269,269],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"github.com/42wim/httpsig@v1.3.0","file":"algorithms.go","lines":[338,338],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/caddyserver/certmagic@v0.25.6","file":"crypto.go","lines":[381,381],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/caddyserver/certmagic@v0.25.6","file":"crypto.go","lines":[383,383],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/caddyserver/certmagic@v0.25.6","file":"crypto.go","lines":[385,385],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/caddyserver/certmagic@v0.25.6","file":"crypto.go","lines":[374,374],"algorithm":"Ed25519","what":"key-generation","verdict":"reachable"},
{"component":"github.com/caddyserver/certmagic@v0.25.6","file":"crypto.go","lines":[377,377],"algorithm":"ECDSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/caddyserver/certmagic@v0.25.6","file":"crypto.go","lines":[379,379],"algorithm":"ECDSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/caddyserver/certmagic@v0.25.6","file":"account.go","lines":[105,105],"algorithm":"ECDSA","what":"key-generation","verdict":"reachable"},
{"component":"github.com/mholt/acmez/v3@v3.1.7","file":"acme/jws.go","lines":[211,211],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/mholt/acmez/v3@v3.1.7","file":"tlsalpn01.go","lines":[67,67],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/go-sql-driver/mysql@v1.11.0","file":"auth_sha256.go","lines":[144,144],"algorithm":"RSA","what":"public-key-encryption","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql@v1.11.0","file":"auth_parsec.go","lines":[74,74],"algorithm":"Ed25519","what":"signature","verdict":"reachable"},
{"component":"github.com/go-sql-driver/mysql@v1.11.0","file":"auth_mysql_native.go","lines":[42,42],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/lib/pq@v1.12.3","file":"conn.go","lines":[1482,1482],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"github.com/azure/go-ntlmssp@v0.1.1","file":"nlmp.go","lines":[52,52],"algorithm":"MD5","what":"mac","verdict":"reachable"},
{"component":"github.com/pquerna/otp@v1.5.0","file":"otp.go","lines":[230,230],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/pquerna/otp@v1.5.0","file":"otp.go","lines":[236,236],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/redis/go-redis/v9@v9.24.1","file":"script.go","lines":[47,47],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/miekg/dns@v1.1.73","file":"dnssec.go","lines":[441,441],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/miekg/dns@v1.1.73","file":"dnssec.go","lines":[455,455],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/miekg/dns@v1.1.73","file":"dnssec.go","lines":[466,466],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"github.com/miekg/dns@v1.1.73","file":"dnssec_keygen.go","lines":[47,47],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/miekg/dns@v1.1.73","file":"dnssec_keyscan.go","lines":[140,140],"algorithm":"Ed25519","what":"key","verdict":"unreachable"},
{"component":"github.com/miekg/dns@v1.1.73","file":"sig0.go","lines":[171,171],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/miekg/dns@v1.1.73","file":"nsecx.go","lines":[29,29],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/uuid@v1.6.0","file":"hash.go","lines":[50,50],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/uuid@v1.6.0","file":"hash.go","lines":[58,58],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/go-ldap/ldap/v3@v3.4.15","file":"bind.go","lines":[455,455],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"xorm.io/xorm@v1.4.3","file":"caches/encode.go","lines":[18,18],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/oauth2@v0.38.0","file":"jws/jws.go","lines":[179,179],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"github.com/google/go-tpm@v0.9.8","file":"tpm2/labeled_kem_rsa.go","lines":[97,97],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"github.com/wneessen/go-mail@v0.8.2","file":"internal/dkim/dkim.go","lines":[383,383],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"}
]}
```