The app reaches only a small part of the RSA, EC, DSA, MD5 and SHA-1 code in its dependencies. I traced this by reading the application code and the dependency sources. I did not build a full call graph. Some verdicts rest on judgement, and I list those below.

**Reachable**
- **RSA key generation:** `RsaKeyService.getRsaKeyPairOrCreate()` calls `new RSAKeyGenerator(4096).generate()`. That runs nimbus-jose-jwt `RSAKeyGenerator`, which calls `KeyPairGenerator.getInstance("RSA")` at lines 89-93.
- **RSA key parsing:** the same method calls `rsaKey.toRSAPublicKey()` and `toRSAPrivateKey()`. These call `RSAKey` `KeyFactory.getInstance("RSA")` at lines 2811 and 2899.
- **RSA signature verification:** `TokenSecurityConfigurer` builds a JWT decoder from the application's RSA JWK, which uses RS256. Verification goes through `RSASSA.getSignerAndVerifier`, which calls `Signature.getInstance("SHA256withRSA")` at lines 130-137.
- **HMAC-SHA1:** the two-factor login code in the application, `DefaultTotpAuthService`, uses the `two-factor-auth` library. Its `TimeBasedOneTimePasswordUtil` computes `HmacSHA1` at lines 557-560. This is an HMAC rather than a bare hash, so you may want to drop it from an MD5/SHA-1 count.

**Unreachable**
- **Database drivers:** MariaDB, MySQL and PostgreSQL are chosen only by configuration profile. The default profile uses H2, and nothing in the application calls the drivers' RSA, Ed25519, MD5 or SHA-1 authentication code. I marked all of it unreachable, but this is a judgement call. Those drivers are runtime dependencies, so if the app runs against one of those databases, these calls would run.
- **Spring Boot:** `ApplicationTemp` computes SHA-1 and is only called from the servlet session-store code. This application is reactive.
- **Other libraries:** none of this is called from the application. It covers:
  - the other nimbus-jose-jwt EC and RSA code;
  - Netty's `SslContext` key parsing and WebSocket MD5 and SHA-1;
  - angus-mail's MD5 authentication;
  - Spring Security's digest and key-converter code;
  - H2's `HASH` function.
- **BouncyCastle:** the application only uses its AES-GCM code. I listed just a few of its RSA, DSA, EC and SHA-1 calls, found by grep. BouncyCastle contains many more that I did not list, and all of them are unreachable.

```json
{"claims": [
{"component":"com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/jwk/gen/RSAKeyGenerator.java","lines":[89,93],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/jwk/RSAKey.java","lines":[2811,2811],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/jwk/RSAKey.java","lines":[2899,2899],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/crypto/impl/RSASSA.java","lines":[130,137],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"com.j256.two-factor-auth/two-factor-auth@1.3","file":"com/j256/twofactorauth/TimeBasedOneTimePasswordUtil.java","lines":[557,560],"algorithm":"HMAC-SHA1","what":"mac","verdict":"reachable"},
{"component":"org.springframework.boot/spring-boot@4.2.0","file":"org/springframework/boot/system/ApplicationTemp.java","lines":[197,197],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"org.mariadb/r2dbc-mariadb@1.4.2","file":"org/mariadb/r2dbc/message/client/NativePasswordPacket.java","lines":[35,35],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"org.mariadb/r2dbc-mariadb@1.4.2","file":"org/mariadb/r2dbc/message/client/Sha256PasswordPacket.java","lines":[65,66],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"org.mariadb/r2dbc-mariadb@1.4.2","file":"org/mariadb/r2dbc/authentication/standard/Sha256PasswordPluginFlow.java","lines":[69,70],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"org.mariadb/r2dbc-mariadb@1.4.2","file":"org/mariadb/r2dbc/authentication/standard/ParsecPasswordPlugin.java","lines":[102,103],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"io.asyncer/r2dbc-mysql@1.4.3","file":"io/asyncer/r2dbc/mysql/authentication/MySqlAuthProvider.java","lines":[168,178],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"org.postgresql/postgresql@42.7.14","file":"org/postgresql/util/MD5Digest.java","lines":[33,33],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.postgresql/postgresql@42.7.14","file":"org/postgresql/util/PasswordUtil.java","lines":[121,121],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"com.h2database/h2@2.5.252","file":"org/h2/security/CipherFactory.java","lines":[158,158],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"org.eclipse.angus/angus-mail@2.0.5","file":"org/eclipse/angus/mail/smtp/DigestMD5.java","lines":[78,78],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.eclipse.angus/angus-mail@2.0.5","file":"org/eclipse/angus/mail/pop3/Protocol.java","lines":[427,427],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"io.netty/netty-handler@4.2.20.Final","file":"io/netty/handler/ssl/SslContext.java","lines":[1307,1307],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"io.netty/netty-handler@4.2.20.Final","file":"io/netty/handler/ssl/SslContext.java","lines":[1310,1310],"algorithm":"DSA","what":"key","verdict":"unreachable"},
{"component":"io.netty/netty-handler@4.2.20.Final","file":"io/netty/handler/ssl/SslContext.java","lines":[1313,1313],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"io.netty/netty-codec-http@4.2.20.Final","file":"io/netty/handler/codec/http/websocketx/WebSocketUtil.java","lines":[37,37],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"io.netty/netty-codec-http@4.2.20.Final","file":"io/netty/handler/codec/http/websocketx/WebSocketUtil.java","lines":[52,52],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/crypto/ECDHEncrypter.java","lines":[255,257],"algorithm":"ECDH","what":"key-generation","verdict":"unreachable"},
{"component":"com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/crypto/ECDH1PUEncrypter.java","lines":[265,267],"algorithm":"ECDH","what":"key-generation","verdict":"unreachable"},
{"component":"com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/crypto/impl/ECDH.java","lines":[167,169],"algorithm":"ECDH","what":"key-exchange","verdict":"unreachable"},
{"component":"com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/crypto/impl/RSA1_5.java","lines":[61,61],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/crypto/impl/RSA1_5.java","lines":[96,96],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/jwk/gen/ECKeyGenerator.java","lines":[79,83],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/jwk/ECKey.java","lines":[1700,1702],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/jwk/ECKey.java","lines":[1767,1769],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/jwk/PEMEncodedKeyParser.java","lines":[146,146],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/util/X509CertUtils.java","lines":[280,280],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"org.springframework.security/spring-security-core@7.2.0","file":"org/springframework/security/converter/RsaKeyConverters.java","lines":[154,154],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"org.springframework.security/spring-security-web@7.2.0","file":"org/springframework/security/web/authentication/www/DigestAuthUtils.java","lines":[183,183],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.springframework.security/spring-security-web@7.2.0","file":"org/springframework/security/web/authentication/password/HaveIBeenPwnedRestApiReactivePasswordChecker.java","lines":[102,102],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"org.springframework.security/spring-security-web@7.2.0","file":"org/springframework/security/web/authentication/password/HaveIBeenPwnedRestApiPasswordChecker.java","lines":[107,107],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"org.bouncycastle/bcpkix-jdk18on@1.86","file":"org/bouncycastle/cert/jcajce/JcaX509ExtensionUtils.java","lines":[55,55],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"org.bouncycastle/bcpkix-jdk18on@1.86","file":"org/bouncycastle/pkix/jcajce/CertPathValidatorUtilities.java","lines":[536,536],"algorithm":"DSA","what":"key","verdict":"unreachable"},
{"component":"org.bouncycastle/bcpkix-jdk18on@1.86","file":"org/bouncycastle/eac/jcajce/JcaPublicKeyConverter.java","lines":[65,65],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jce/provider/ProvOcspRevocationChecker.java","lines":[520,520],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jce/provider/ProvOcspRevocationChecker.java","lines":[572,572],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"}
]}
```