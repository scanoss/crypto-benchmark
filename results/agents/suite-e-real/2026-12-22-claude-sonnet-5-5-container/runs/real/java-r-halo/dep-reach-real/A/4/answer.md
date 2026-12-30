I did not find every use. The dependency set is very large, and I did not enumerate the BouncyCastle jars (`bcprov`, `bcpkix`, `bcutil`) or the remaining uses in dependencies such as Tomcat, Tika and Lucene.

**Reachable (call path from `Application.main`)**
- `RsaKeyService.afterPropertiesSet` (app code) creates an `RSAKeyGenerator`. In nimbus-jose-jwt that gives `RSAKeyGenerator` (RSA key-pair generation) and `RSAKey` `toRSAPublicKey` / `toRSAPrivateKey` (RSA `KeyFactory`).
- `JwtProperties` calls `RsaKeyConverters.x509()` and `pkcs8()`, which reach the RSA `KeyFactory` in spring-security-core.
- `TokenAuthenticationManager` holds a `ReactiveJwtDecoder`, with JWS algorithm RS256 as the default. I take this to run the nimbus `RSASSA` RSA signature code. I did not trace the decoder's construction, so this one is an inference.

**Unreachable**
- **Spring Boot:** `ApplicationTemp` is only used by the servlet `SessionStoreDirectory`, and this app is reactive. `PemPrivateKeyParser` and `CertificateMatcher` run only if an SSL bundle is configured.
- **Spring Security:** the app's password encoder is `DelegatingPasswordEncoder` with Argon2 and bcrypt only. That means the MD5 and SHA-1 `MessageDigest` encoders are never built. The digest-auth filter, the HaveIBeenPwned checkers and `RsaKeyHelper` / `KeyStoreKeyFactory` are not used either.
- **Logback:** `MD5Util` is used only by the file-watch (scan) feature.
- **Database drivers (MariaDB, MySQL, PostgreSQL, h2):** the default database is h2. The other drivers are selected only by profile configuration, which is not a call path. h2's RSA is used only for TLS.
- **Netty:** `SslContext` and `SelfSignedCertificate` run only when TLS is configured. The WebSocket MD5 and SHA-1 handshake code is not used.
- **angus-mail:** the DIGEST-MD5 and POP3 APOP code is not used.
- **nimbus-jose-jwt:** the EC, ECDH and RSA1_5 (RSA encryption) classes are never called.

```json
{"claims": [
{"component":"com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/jwk/gen/RSAKeyGenerator.java","lines":[89,93],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/jwk/RSAKey.java","lines":[2811,2811],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/jwk/RSAKey.java","lines":[2899,2899],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/crypto/impl/RSASSA.java","lines":[134,136],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"org.springframework.security/spring-security-core@7.2.0","file":"org/springframework/security/converter/RsaKeyConverters.java","lines":[154,154],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/crypto/ECDHEncrypter.java","lines":[255,257],"algorithm":"ECDH","what":"key-generation","verdict":"unreachable"},
{"component":"com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/crypto/ECDH1PUEncrypter.java","lines":[265,267],"algorithm":"ECDH","what":"key-generation","verdict":"unreachable"},
{"component":"com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/crypto/impl/ECDH.java","lines":[167,169],"algorithm":"ECDH","what":"key-exchange","verdict":"unreachable"},
{"component":"com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/crypto/impl/ECDSA.java","lines":[128,130],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/crypto/impl/RSA1_5.java","lines":[61,61],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/crypto/impl/RSA1_5.java","lines":[96,96],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/jwk/gen/ECKeyGenerator.java","lines":[79,83],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/jwk/ECKey.java","lines":[1700,1702],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/jwk/ECKey.java","lines":[1767,1769],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"ch.qos.logback/logback-core@1.6.6","file":"ch/qos/logback/core/util/MD5Util.java","lines":[29,29],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.springframework.boot/spring-boot@4.2.0","file":"org/springframework/boot/system/ApplicationTemp.java","lines":[197,197],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"org.springframework.boot/spring-boot@4.2.0","file":"org/springframework/boot/ssl/pem/PemPrivateKeyParser.java","lines":[243,243],"algorithm":"unknown","what":"key","verdict":"unreachable"},
{"component":"org.springframework.boot/spring-boot@4.2.0","file":"org/springframework/boot/ssl/pem/PemPrivateKeyParser.java","lines":[252,252],"algorithm":"unknown","what":"key","verdict":"unreachable"},
{"component":"org.springframework.boot/spring-boot-autoconfigure@4.2.0","file":"org/springframework/boot/autoconfigure/ssl/CertificateMatcher.java","lines":[54,54],"algorithm":"unknown","what":"signature","verdict":"unreachable"},
{"component":"org.springframework.security/spring-security-web@7.2.0","file":"org/springframework/security/web/authentication/www/DigestAuthUtils.java","lines":[183,183],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.springframework.security/spring-security-web@7.2.0","file":"org/springframework/security/web/authentication/password/HaveIBeenPwnedRestApiReactivePasswordChecker.java","lines":[102,102],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"org.springframework.security/spring-security-web@7.2.0","file":"org/springframework/security/web/authentication/password/HaveIBeenPwnedRestApiPasswordChecker.java","lines":[107,107],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"org.springframework.security/spring-security-crypto@7.2.0","file":"org/springframework/security/crypto/encrypt/RsaKeyHelper.java","lines":[93,93],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"org.springframework.security/spring-security-crypto@7.2.0","file":"org/springframework/security/crypto/encrypt/RsaKeyHelper.java","lines":[156,156],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"org.springframework.security/spring-security-crypto@7.2.0","file":"org/springframework/security/crypto/encrypt/RsaKeyHelper.java","lines":[249,249],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"org.springframework.security/spring-security-crypto@7.2.0","file":"org/springframework/security/crypto/encrypt/KeyStoreKeyFactory.java","lines":[91,91],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"com.h2database/h2@2.5.252","file":"org/h2/security/CipherFactory.java","lines":[158,158],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"org.mariadb/r2dbc-mariadb@1.4.2","file":"org/mariadb/r2dbc/message/client/Sha256PasswordPacket.java","lines":[65,65],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"org.mariadb/r2dbc-mariadb@1.4.2","file":"org/mariadb/r2dbc/message/client/NativePasswordPacket.java","lines":[35,35],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"org.mariadb/r2dbc-mariadb@1.4.2","file":"org/mariadb/r2dbc/authentication/standard/ParsecPasswordPlugin.java","lines":[102,103],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"org.mariadb/r2dbc-mariadb@1.4.2","file":"org/mariadb/r2dbc/authentication/standard/Sha256PasswordPluginFlow.java","lines":[69,69],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"io.asyncer/r2dbc-mysql@1.4.3","file":"io/asyncer/r2dbc/mysql/authentication/MySqlAuthProvider.java","lines":[168,168],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"io.asyncer/r2dbc-mysql@1.4.3","file":"io/asyncer/r2dbc/mysql/authentication/MySqlAuthProvider.java","lines":[174,176],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"org.postgresql/postgresql@42.7.14","file":"org/postgresql/util/MD5Digest.java","lines":[33,33],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.postgresql/postgresql@42.7.14","file":"org/postgresql/util/PasswordUtil.java","lines":[121,121],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.eclipse.angus/angus-mail@2.0.5","file":"org/eclipse/angus/mail/smtp/DigestMD5.java","lines":[78,78],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.eclipse.angus/angus-mail@2.0.5","file":"org/eclipse/angus/mail/pop3/Protocol.java","lines":[427,427],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"io.netty/netty-handler@4.2.20.Final","file":"io/netty/handler/ssl/SslContext.java","lines":[1307,1307],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"io.netty/netty-handler@4.2.20.Final","file":"io/netty/handler/ssl/SslContext.java","lines":[1310,1310],"algorithm":"DSA","what":"key","verdict":"unreachable"},
{"component":"io.netty/netty-handler@4.2.20.Final","file":"io/netty/handler/ssl/SslContext.java","lines":[1313,1313],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"io.netty/netty-handler@4.2.20.Final","file":"io/netty/handler/ssl/util/SelfSignedCertificate.java","lines":[488,488],"algorithm":"unknown","what":"key-generation","verdict":"unreachable"},
{"component":"io.netty/netty-codec-http@4.2.20.Final","file":"io/netty/handler/codec/http/websocketx/WebSocketUtil.java","lines":[37,37],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"io.netty/netty-codec-http@4.2.20.Final","file":"io/netty/handler/codec/http/websocketx/WebSocketUtil.java","lines":[52,52],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"}
]}
```