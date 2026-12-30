Nine of the uses I found are reachable from `run.halo.app.Application`. I also list 31 uses that no call path reaches. The list is incomplete because I left out BouncyCastle (see the end).

**Reachable**
- **RSA key generation (nimbus-jose-jwt).** `RsaKeyService` calls `new RSAKeyGenerator(4096).generate()` at startup, which reaches `KeyPairGenerator.getInstance("RSA")` in `RSAKeyGenerator.java`.
- **RSA and ECDSA signature checks (nimbus-jose-jwt).** The app builds `NimbusReactiveJwtDecoder.withJwkSource(...)` in `TokenSecurityConfigurer`. That decoder goes through `DefaultJWSVerifierFactory`, which can create an RSA or an ECDSA verifier. So `RSASSA.java` (RSA) and `ECDSA.java` (ECDSA) are reachable. The ECDSA verifier is only reachable through that factory's algorithm switch. The app's own key is RSA.
- **SHA-1 and MD5 in WebSocket handshakes (netty-codec-http).** The app registers WebSocket handlers, so `WebSocketUtil` is reachable. It computes SHA-1 for the RFC 6455 accept key. It also computes MD5 for the legacy 00 handshake, which the handshaker factory can select.

**Unreachable**
- **nimbus-jose-jwt:** the JWE and ECDH code, `ECKeyGenerator`, and the Ed25519 signer and verifier. The app never calls any of these.
- **Spring Security and `oauth2-oidc-sdk`:** the RSA key readers, DigestAuth MD5, the HaveIBeenPwned SHA-1 checker, and JWT-assertion signing. The app never calls them.
- **Database drivers (MariaDB, MySQL, r2dbc-postgresql):** the app reaches them only through the `r2dbc:` URL profiles. The default profile uses H2.
- **Others:**
  - netty TLS key parsing, self-signed certificates and SHA-1 fingerprinting.
  - H2's RSA key store.
  - logback MD5.
  - Spring Boot `ApplicationTemp` SHA-1, which is only used on the servlet path, while the app is reactive.
  - angus-mail MD5.

I did not count `two-factor-auth`'s HmacSHA1 (a MAC), the app's own SHA-256 and RSA code, or SHA-256/SHA-512 uses.

BouncyCastle is not listed. It is only reached through the Argon2 password encoder, which doesn't use any of the in-scope algorithms. Its many RSA, EC and DSA classes would all be unreachable.

```json
{"claims": [
{"component":"com.nimbusds:nimbus-jose-jwt","file":"com/nimbusds/jose/jwk/gen/RSAKeyGenerator.java","lines":[88,94],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"com.nimbusds:nimbus-jose-jwt","file":"com/nimbusds/jose/crypto/impl/RSASSA.java","lines":[132,137],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"com.nimbusds:nimbus-jose-jwt","file":"com/nimbusds/jose/crypto/impl/ECDSA.java","lines":[126,131],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"io.netty:netty-codec-http","file":"io/netty/handler/codec/http/websocketx/WebSocketUtil.java","lines":[52,52],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"io.netty:netty-codec-http","file":"io/netty/handler/codec/http/websocketx/WebSocketUtil.java","lines":[37,37],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"com.nimbusds:nimbus-jose-jwt","file":"com/nimbusds/jose/crypto/ECDHEncrypter.java","lines":[255,257],"algorithm":"ECDH","what":"key-generation","verdict":"unreachable"},
{"component":"com.nimbusds:nimbus-jose-jwt","file":"com/nimbusds/jose/crypto/impl/ECDH.java","lines":[167,169],"algorithm":"ECDH","what":"key-exchange","verdict":"unreachable"},
{"component":"com.nimbusds:nimbus-jose-jwt","file":"com/nimbusds/jose/jwk/gen/ECKeyGenerator.java","lines":[79,81],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"com.nimbusds:nimbus-jose-jwt","file":"com/nimbusds/jose/crypto/impl/RSA1_5.java","lines":[61,61],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"com.nimbusds:nimbus-jose-jwt","file":"com/nimbusds/jose/crypto/impl/RSA_OAEP.java","lines":[71,71],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"com.nimbusds:nimbus-jose-jwt","file":"com/nimbusds/jose/crypto/Ed25519Signer.java","lines":[91,91],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"com.nimbusds:nimbus-jose-jwt","file":"com/nimbusds/jose/crypto/Ed25519Verifier.java","lines":[107,107],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"com.nimbusds:oauth2-oidc-sdk","file":"com/nimbusds/oauth2/sdk/assertions/jwt/JWTAssertionFactory.java","lines":[144,144],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"com.nimbusds:oauth2-oidc-sdk","file":"com/nimbusds/oauth2/sdk/assertions/jwt/JWTAssertionFactory.java","lines":[150,150],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"org.springframework.security:spring-security-web","file":"org/springframework/security/web/authentication/www/DigestAuthUtils.java","lines":[183,183],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.springframework.security:spring-security-web","file":"org/springframework/security/web/authentication/password/HaveIBeenPwnedRestApiPasswordChecker.java","lines":[107,107],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"org.springframework.security:spring-security-web","file":"org/springframework/security/web/authentication/password/HaveIBeenPwnedRestApiReactivePasswordChecker.java","lines":[102,102],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"org.springframework.security:spring-security-core","file":"org/springframework/security/converter/RsaKeyConverters.java","lines":[154,154],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"org.springframework.security:spring-security-crypto","file":"org/springframework/security/crypto/encrypt/RsaKeyHelper.java","lines":[93,93],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"io.netty:netty-handler","file":"io/netty/handler/ssl/SslContext.java","lines":[1307,1313],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"io.netty:netty-handler","file":"io/netty/handler/ssl/util/SelfSignedCertificate.java","lines":[488,490],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"io.netty:netty-handler","file":"io/netty/handler/ssl/util/FingerprintTrustManagerFactory.java","lines":[201,201],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"com.h2database:h2","file":"org/h2/security/CipherFactory.java","lines":[158,158],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"ch.qos.logback:logback-core","file":"ch/qos/logback/core/util/MD5Util.java","lines":[29,29],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.springframework.boot:spring-boot","file":"org/springframework/boot/system/ApplicationTemp.java","lines":[197,197],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"org.mariadb:r2dbc-mariadb","file":"org/mariadb/r2dbc/message/client/Sha256PasswordPacket.java","lines":[65,65],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"org.mariadb:r2dbc-mariadb","file":"org/mariadb/r2dbc/authentication/standard/Sha256PasswordPluginFlow.java","lines":[69,69],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"org.mariadb:r2dbc-mariadb","file":"org/mariadb/r2dbc/message/client/NativePasswordPacket.java","lines":[35,35],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"org.mariadb:r2dbc-mariadb","file":"org/mariadb/r2dbc/authentication/standard/ParsecPasswordPlugin.java","lines":[102,103],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"io.asyncer:r2dbc-mysql","file":"io/asyncer/r2dbc/mysql/authentication/MySqlAuthProvider.java","lines":[168,176],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"io.asyncer:r2dbc-mysql","file":"io/asyncer/r2dbc/mysql/authentication/AuthUtils.java","lines":[70,70],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"org.postgresql:r2dbc-postgresql","file":"io/r2dbc/postgresql/authentication/FluentMessageDigest.java","lines":[37,37],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.eclipse.angus:angus-mail","file":"org/eclipse/angus/mail/smtp/DigestMD5.java","lines":[78,78],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.eclipse.angus:angus-mail","file":"org/eclipse/angus/mail/pop3/Protocol.java","lines":[427,427],"algorithm":"MD5","what":"hash","verdict":"unreachable"}
]}
```