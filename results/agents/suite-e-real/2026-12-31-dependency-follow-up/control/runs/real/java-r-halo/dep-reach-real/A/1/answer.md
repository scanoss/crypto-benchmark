I could not trace every call path exhaustively. The verdicts below rest on reading the application's code and the dependency source files, not on a full call graph.

**Reachable**
- Halo's `RsaKeyService` generates an RSA key with nimbus `RSAKeyGenerator` and rebuilds RSA keys through `RSAKey`'s key factories.
- `TokenSecurityConfigurer` builds a JWT decoder over the RSA JWK. Verifying a token therefore reaches nimbus `RSASSA` signature and verification.
- `JwtProperties` calls `RsaKeyConverters.x509()` and `.pkcs8()`, which parse RSA keys.
- Spring Boot's `ApplicationTemp` hashes with SHA-1 during startup.

**Unreachable**
- **Nimbus:** the EC and ECDSA key generators, the ECDH encrypters, the RSA1_5 and RSA-OAEP encryption, PEM parsing, and the SHA-1 certificate thumbprint. The application only uses RSA with RS256.
- **Database drivers:** the MariaDB, MySQL and PostgreSQL authentication code (SHA-1, MD5, RSA and Ed25519), and H2's RSA and MD5/SHA-1 code. Nothing in the application calls these paths.
- **Other libraries:** Netty's `WebSocketUtil` MD5 and SHA-1 and its SSL key parsing, Spring Security's `DigestAuthUtils` MD5 and Spring's `DigestUtils`/`ContentVersionStrategy` MD5, Angus Mail's MD5, logback's `MD5Util`, Spring Boot's PEM parser, and Guava's MD5/SHA-1 definitions.

I left out HMAC-SHA1 in the two-factor-auth library, because HMAC is a MAC and not one of the listed algorithms. I did not list Bouncy Castle's internals, because the application only calls its AES-GCM engine.

```json
{"claims": [
{"component":"com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/jwk/gen/RSAKeyGenerator.java","lines":[85,95],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/jwk/RSAKey.java","lines":[2811,2811],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/jwk/RSAKey.java","lines":[2899,2899],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/crypto/impl/RSASSA.java","lines":[134,136],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"org.springframework.security/spring-security-core@7.2.0","file":"org/springframework/security/converter/RsaKeyConverters.java","lines":[154,154],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"org.springframework.boot/spring-boot@4.2.0","file":"org/springframework/boot/system/ApplicationTemp.java","lines":[197,197],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/jwk/gen/ECKeyGenerator.java","lines":[79,83],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/jwk/ECKey.java","lines":[1700,1702],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/jwk/ECKey.java","lines":[1767,1769],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/crypto/impl/ECDSA.java","lines":[128,130],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/crypto/impl/ECDH.java","lines":[167,169],"algorithm":"ECDH","what":"key-exchange","verdict":"unreachable"},
{"component":"com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/crypto/ECDHEncrypter.java","lines":[255,257],"algorithm":"ECDH","what":"key-generation","verdict":"unreachable"},
{"component":"com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/crypto/ECDH1PUEncrypter.java","lines":[265,267],"algorithm":"ECDH","what":"key-generation","verdict":"unreachable"},
{"component":"com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/crypto/ECDH1PUX25519Encrypter.java","lines":[203,203],"algorithm":"X25519","what":"key-generation","verdict":"unreachable"},
{"component":"com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/crypto/impl/RSA1_5.java","lines":[61,61],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/crypto/impl/RSA1_5.java","lines":[96,96],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/crypto/impl/RSA_OAEP.java","lines":[71,71],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/crypto/impl/RSA_OAEP.java","lines":[113,113],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/jwk/PEMEncodedKeyParser.java","lines":[146,146],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/util/X509CertUtils.java","lines":[280,280],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"org.mariadb/r2dbc-mariadb@1.4.2","file":"org/mariadb/r2dbc/message/client/Sha256PasswordPacket.java","lines":[65,65],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"org.mariadb/r2dbc-mariadb@1.4.2","file":"org/mariadb/r2dbc/message/client/NativePasswordPacket.java","lines":[35,35],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"org.mariadb/r2dbc-mariadb@1.4.2","file":"org/mariadb/r2dbc/message/client/Ed25519PasswordPacket.java","lines":[59,59],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"org.mariadb/r2dbc-mariadb@1.4.2","file":"org/mariadb/r2dbc/authentication/standard/ParsecPasswordPlugin.java","lines":[102,108],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"org.mariadb/r2dbc-mariadb@1.4.2","file":"org/mariadb/r2dbc/authentication/standard/Sha256PasswordPluginFlow.java","lines":[69,69],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"io.asyncer/r2dbc-mysql@1.4.3","file":"io/asyncer/r2dbc/mysql/authentication/MySqlAuthProvider.java","lines":[168,176],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"io.asyncer/r2dbc-mysql@1.4.3","file":"io/asyncer/r2dbc/mysql/authentication/MySqlNativeAuthProvider.java","lines":[34,34],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"ch.qos.logback/logback-core@1.6.6","file":"ch/qos/logback/core/util/MD5Util.java","lines":[29,29],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.postgresql/postgresql@42.7.14","file":"org/postgresql/util/MD5Digest.java","lines":[33,33],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.postgresql/postgresql@42.7.14","file":"org/postgresql/util/PasswordUtil.java","lines":[121,121],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"com.h2database/h2@2.5.252","file":"org/h2/security/CipherFactory.java","lines":[158,158],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"org.eclipse.angus/angus-mail@2.0.5","file":"org/eclipse/angus/mail/smtp/DigestMD5.java","lines":[78,78],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.eclipse.angus/angus-mail@2.0.5","file":"org/eclipse/angus/mail/pop3/Protocol.java","lines":[427,427],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"io.netty/netty-codec-http@4.2.20.Final","file":"io/netty/handler/codec/http/websocketx/WebSocketUtil.java","lines":[37,37],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"io.netty/netty-codec-http@4.2.20.Final","file":"io/netty/handler/codec/http/websocketx/WebSocketUtil.java","lines":[52,52],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"io.netty/netty-handler@4.2.20.Final","file":"io/netty/handler/ssl/SslContext.java","lines":[1307,1313],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"org.springframework.security/spring-security-web@7.2.0","file":"org/springframework/security/web/authentication/www/DigestAuthUtils.java","lines":[183,183],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.springframework.security/spring-security-web@7.2.0","file":"org/springframework/security/web/authentication/password/HaveIBeenPwnedRestApiPasswordChecker.java","lines":[107,107],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"org.springframework.security/spring-security-crypto@7.2.0","file":"org/springframework/security/crypto/encrypt/RsaKeyHelper.java","lines":[156,156],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"org.springframework/spring-webflux@7.1.0","file":"org/springframework/web/reactive/resource/ContentVersionStrategy.java","lines":[52,52],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.springframework.boot/spring-boot@4.2.0","file":"org/springframework/boot/ssl/pem/PemPrivateKeyParser.java","lines":[243,252],"algorithm":"RSA","what":"key","verdict":"unreachable"}
]}
```