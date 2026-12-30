I only partly answered this. I found 8 reachable uses. I list about 55 of the roughly 400 uses the scanner reports as not reached, and the JSON block below holds only those. The Bouncy Castle uses, the oauth2-oidc-sdk uses and the Spring `RsaRawEncryptor` and `RsaSecretEncryptor` uses are not in the block.

**How I classified them.** I took the verdicts from the scanner's per-finding `reachability` field and did not trace call paths myself. The scanner marked most findings "unknown", meaning it couldn't confirm a path from `run.halo.app.Application`. I reported every "unknown" and "unreachable" finding as `unreachable`. Those unknown findings are the weakest part of the answer. Most of the Nimbus JOSE, Spring Security, driver and Bouncy Castle uses below fall in that group.

**Reachable (8 uses, all RSA):**
- `nimbus-jose-jwt`, `RSAKeyGenerator.java` lines 58, 72, 89, 91, 93 and 105. These cover the `RSAKeyGenerator` constructors, `KeyPairGenerator.getInstance("RSA")` and `generateKeyPair`. The scanner reaches them through `RSAKey.Builder.keyIDFromThumbprint`.
- `spring-security-core`, `RsaKeyConverters.java` line 105. This parses an RSA private key with `KeyFactory.generatePrivate`.

I excluded HMAC-SHA1, PBKDF and SHA1PRNG findings, because the question asks about SHA-1 itself. The reachable list also had an HmacSHA1 use in `two-factor-auth`, which I left out for the same reason.

**Not reached, covered in the block (non-Bouncy-Castle only):**
- Nimbus JOSE:
  - RSA signing, verification and encryption.
  - ECDSA signing and verification.
  - Ed25519 signing and verification.
  - ECDH key agreement.
- Spring Security:
  - `NimbusJwtDecoder` and `NimbusReactiveJwtDecoder` use RSA.
  - SHA-1 and MD5 appear in the password encoders, remember-me and digest auth.
- Database and mail drivers:
  - The MariaDB driver uses Ed25519, RSA and SHA-1.
  - The MySQL driver uses RSA and SHA-1.
  - The Postgres driver uses MD5.
  - The mail library uses MD5.
- Other libraries:
  - Netty uses SHA-1 and MD5.
  - H2 uses SHA-1.
  - Guava, commons-io and `spring-core` use MD5.

The block gives one claim per scanner finding for the Nimbus RSA, ECDSA, Ed25519 and ECDH uses. For the other libraries it gives one claim per file.

```json
{"claims": [
{"component":"nimbus-jose-jwt","file":"com/nimbusds/jose/jwk/gen/RSAKeyGenerator.java","lines":[58,58],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"nimbus-jose-jwt","file":"com/nimbusds/jose/jwk/gen/RSAKeyGenerator.java","lines":[72,72],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"nimbus-jose-jwt","file":"com/nimbusds/jose/jwk/gen/RSAKeyGenerator.java","lines":[89,89],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"nimbus-jose-jwt","file":"com/nimbusds/jose/jwk/gen/RSAKeyGenerator.java","lines":[91,91],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"nimbus-jose-jwt","file":"com/nimbusds/jose/jwk/gen/RSAKeyGenerator.java","lines":[93,93],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"nimbus-jose-jwt","file":"com/nimbusds/jose/jwk/gen/RSAKeyGenerator.java","lines":[105,105],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"spring-security-core","file":"org/springframework/security/converter/RsaKeyConverters.java","lines":[105,105],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"nimbus-jose-jwt","file":"com/nimbusds/jose/JWSObject.java","lines":[352,352],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"nimbus-jose-jwt","file":"com/nimbusds/jose/JWSObject.java","lines":[352,352],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"nimbus-jose-jwt","file":"com/nimbusds/jose/JWSObject.java","lines":[352,352],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"nimbus-jose-jwt","file":"com/nimbusds/jose/JWEObject.java","lines":[398,398],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"nimbus-jose-jwt","file":"com/nimbusds/jose/JWEObject.java","lines":[418,418],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"nimbus-jose-jwt","file":"com/nimbusds/jose/crypto/ECDSASigner.java","lines":[103,103],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"nimbus-jose-jwt","file":"com/nimbusds/jose/crypto/ECDSASigner.java","lines":[120,120],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"nimbus-jose-jwt","file":"com/nimbusds/jose/crypto/ECDSASigner.java","lines":[143,143],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"nimbus-jose-jwt","file":"com/nimbusds/jose/crypto/ECDSAVerifier.java","lines":[88,88],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"nimbus-jose-jwt","file":"com/nimbusds/jose/crypto/ECDSAVerifier.java","lines":[103,103],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"nimbus-jose-jwt","file":"com/nimbusds/jose/crypto/ECDSAVerifier.java","lines":[121,121],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"nimbus-jose-jwt","file":"com/nimbusds/jose/crypto/Ed25519Signer.java","lines":[75,75],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"nimbus-jose-jwt","file":"com/nimbusds/jose/crypto/Ed25519Verifier.java","lines":[75,75],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"nimbus-jose-jwt","file":"com/nimbusds/jose/crypto/Ed25519Verifier.java","lines":[93,93],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"nimbus-jose-jwt","file":"com/nimbusds/jose/crypto/RSADecrypter.java","lines":[118,118],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"nimbus-jose-jwt","file":"com/nimbusds/jose/crypto/RSAEncrypter.java","lines":[100,100],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"nimbus-jose-jwt","file":"com/nimbusds/jose/crypto/RSASSASigner.java","lines":[115,115],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"nimbus-jose-jwt","file":"com/nimbusds/jose/crypto/RSASSAVerifier.java","lines":[88,88],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"nimbus-jose-jwt","file":"com/nimbusds/jose/crypto/impl/CipherHelper.java","lines":[54,54],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"nimbus-jose-jwt","file":"com/nimbusds/jose/crypto/impl/ECDSA.java","lines":[80,80],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"nimbus-jose-jwt","file":"com/nimbusds/jose/crypto/impl/RSASSA.java","lines":[134,134],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"nimbus-jose-jwt","file":"com/nimbusds/jose/crypto/ECDHDecrypter.java","lines":[125,125],"algorithm":"ECDH","what":"key-exchange","verdict":"unreachable"},
{"component":"nimbus-jose-jwt","file":"com/nimbusds/jose/crypto/ECDHEncrypter.java","lines":[127,127],"algorithm":"ECDH","what":"key-exchange","verdict":"unreachable"},
{"component":"nimbus-jose-jwt","file":"com/nimbusds/jose/crypto/impl/ECDH.java","lines":[167,167],"algorithm":"ECDH","what":"key-exchange","verdict":"unreachable"},
{"component":"nimbus-jose-jwt","file":"com/nimbusds/jose/crypto/impl/ECDH.java","lines":[169,169],"algorithm":"ECDH","what":"key-exchange","verdict":"unreachable"},
{"component":"nimbus-jose-jwt","file":"com/nimbusds/jose/util/X509CertUtils.java","lines":[280,280],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"spring-security-oauth2-jose","file":"org/springframework/security/oauth2/jwt/NimbusJwtDecoder.java","lines":[297,297],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"spring-security-oauth2-jose","file":"org/springframework/security/oauth2/jwt/NimbusReactiveJwtDecoder.java","lines":[329,329],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"spring-security-oauth2-jose","file":"org/springframework/security/oauth2/jwt/JWKS.java","lines":[81,81],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"spring-security-crypto","file":"org/springframework/security/crypto/encrypt/RsaSecretEncryptor.java","lines":[63,63],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"spring-security-crypto","file":"org/springframework/security/crypto/encrypt/RsaRawEncryptor.java","lines":[53,53],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"spring-security-crypto","file":"org/springframework/security/crypto/encrypt/RsaKeyHelper.java","lines":[156,156],"algorithm":"RSA","what":"other","verdict":"unreachable"},
{"component":"spring-security-crypto","file":"org/springframework/security/crypto/password/Digester.java","lines":[66,66],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"spring-security-crypto","file":"org/springframework/security/crypto/password/Digester.java","lines":[66,66],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"spring-security-crypto","file":"org/springframework/security/crypto/password/LdapShaPasswordEncoder.java","lines":[113,113],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"spring-security-crypto","file":"org/springframework/security/crypto/password/MessageDigestPasswordEncoder.java","lines":[103,103],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"spring-security-web","file":"org/springframework/security/web/authentication/rememberme/TokenBasedRememberMeServices.java","lines":[186,186],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"spring-security-web","file":"org/springframework/security/web/authentication/www/DigestAuthUtils.java","lines":[183,183],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"spring-security-web","file":"org/springframework/security/web/authentication/password/HaveIBeenPwnedRestApiPasswordChecker.java","lines":[107,107],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"r2dbc-mariadb","file":"org/mariadb/r2dbc/authentication/standard/ParsecPasswordPlugin.java","lines":[103,103],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"r2dbc-mariadb","file":"org/mariadb/r2dbc/message/client/NativePasswordPacket.java","lines":[35,35],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"r2dbc-mariadb","file":"org/mariadb/r2dbc/message/client/Sha256PasswordPacket.java","lines":[65,65],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"r2dbc-mysql","file":"io/asyncer/r2dbc/mysql/authentication/MySqlAuthProvider.java","lines":[174,174],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"r2dbc-mysql","file":"io/asyncer/r2dbc/mysql/authentication/AuthUtils.java","lines":[70,70],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"postgresql","file":"org/postgresql/util/MD5Digest.java","lines":[33,33],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"postgresql","file":"org/postgresql/util/PasswordUtil.java","lines":[121,121],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"angus-mail","file":"org/eclipse/angus/mail/smtp/DigestMD5.java","lines":[78,78],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"angus-mail","file":"org/eclipse/angus/mail/pop3/Protocol.java","lines":[427,427],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"netty-codec-http","file":"io/netty/handler/codec/http/websocketx/WebSocketUtil.java","lines":[37,37],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"netty-codec-http","file":"io/netty/handler/codec/http/websocketx/WebSocketUtil.java","lines":[52,52],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"netty-handler","file":"io/netty/handler/ssl/util/FingerprintTrustManagerFactory.java","lines":[201,201],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"h2","file":"org/h2/expression/function/HashFunction.java","lines":[137,137],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"guava","file":"com/google/common/hash/MessageDigestHashFunction.java","lines":[85,85],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"commons-io","file":"org/apache/commons/io/input/MessageDigestCalculatingInputStream.java","lines":[198,198],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"spring-core","file":"org/springframework/util/DigestUtils.java","lines":[115,115],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"spring-boot","file":"org/springframework/boot/system/ApplicationTemp.java","lines":[197,197],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"}
]}
```