I found 42 uses in the dependencies, and only 7 of them are reachable. I did not list the Bouncy Castle uses, which are all unreachable.

I judged reachability by reading the source, not from the inventory's reachability labels, which look unreliable. I traced from `run.halo.app.Application` into the app code and then into the dependencies.

**Reachable**
- **RSA key pair:** `RsaKeyService` calls `new RSAKeyGenerator(4096).generate()`. That reaches `KeyPairGenerator.getInstance("RSA")` in Nimbus `RSAKeyGenerator`, lines 89–93.
- **RSA key conversion:** `RsaKeyService` also calls `rsaKey.toRSAPublicKey()` and `toRSAPrivateKey()`. Those reach `KeyFactory.getInstance("RSA")` in Nimbus `RSAKey`, lines 2811 and 2899.
- **RSA JWT verification:** `TokenSecurityConfigurer` builds a `NimbusReactiveJwtDecoder` with an RS256 JWK. Verification reaches `Signature.getInstance(...)` in Nimbus `RSASSA`, lines 134–136.
- **HMAC-SHA1:** the TOTP two-factor check reaches `Mac.getInstance("HmacSHA1")` in `TimeBasedOneTimePasswordUtil`, line 559.
- **SHA-1:** the app serves WebSocket endpoints through reactor-netty. The handshake reaches `MessageDigest.getInstance("SHA1")` in netty `WebSocketUtil`, line 52.

**Unreachable**
- **Nimbus EC, ECDH and RSA-1_5:** the app only uses RS256. The EC key generation, ECDH, ECDSA, PEM parsing and RSA1_5 code is never called.
- **Database drivers:** the default database is H2, and the MySQL, MariaDB and PostgreSQL drivers are selected only by profile configuration. Their MD5, SHA-1, RSA and Ed25519 authentication code is never called. H2's own RSA and SHA-1 code is also not called.
- **Netty TLS, certificate and fingerprint code:** the app has no TLS or self-signed-certificate setup, so none of it is called. The netty MD5 handshake (line 37) is for the old hybi-00 protocol and is not called.
- **Spring Security and Boot:** the app builds its own `DelegatingPasswordEncoder` with Argon2 and bcrypt. So the MD5 and SHA-1 encoders, RSA key helpers, digest auth, HaveIBeenPwned and PEM parsing are not called.
- **Spring Boot `ApplicationTemp`:** it is only used by the servlet stack, and this app is reactive.
- **Spring `DigestUtils` MD5:** nothing in the app configures a `VersionResourceResolver`, so it is not called.
- **Logback `MD5Util`:** it is only called when logback is set to watch its configuration file.
- **Angus Mail:** the MD5 and HmacMD5 authentication mechanisms are only used if the server selects them.

I treated the database drivers as unreachable because the default path never selects them. A static call graph that follows service-loader discovery could count them as reachable.

**Bouncy Castle:** the app only calls Bouncy Castle for AES-GCM backup encryption and for Argon2, so its RSA, DSA, EC, Ed25519, X25519, MD5 and SHA-1 code is all unreachable. There are hundreds of such call sites and I did not list them one by one.

```json
{"claims": [
{"component":"pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/jwk/gen/RSAKeyGenerator.java","lines":[89,93],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/jwk/RSAKey.java","lines":[2811,2811],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/jwk/RSAKey.java","lines":[2899,2899],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/crypto/impl/RSASSA.java","lines":[134,136],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"pkg:maven/com.j256.two-factor-auth/two-factor-auth@1.3","file":"com/j256/twofactorauth/TimeBasedOneTimePasswordUtil.java","lines":[559,559],"algorithm":"HMAC-SHA1","what":"mac","verdict":"reachable"},
{"component":"pkg:maven/io.netty/netty-codec-http@4.2.20.Final","file":"io/netty/handler/codec/http/websocketx/WebSocketUtil.java","lines":[52,52],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"pkg:maven/io.netty/netty-codec-http@4.2.20.Final","file":"io/netty/handler/codec/http/websocketx/WebSocketUtil.java","lines":[37,37],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/jwk/gen/ECKeyGenerator.java","lines":[79,83],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/jwk/ECKey.java","lines":[1700,1702],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/jwk/ECKey.java","lines":[1767,1769],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/jwk/PEMEncodedKeyParser.java","lines":[146,146],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/crypto/impl/ECDSA.java","lines":[128,130],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/crypto/impl/ECDH.java","lines":[167,169],"algorithm":"ECDH","what":"key-exchange","verdict":"unreachable"},
{"component":"pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/crypto/ECDHEncrypter.java","lines":[255,257],"algorithm":"ECDH","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/crypto/ECDH1PUEncrypter.java","lines":[265,267],"algorithm":"ECDH","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/crypto/impl/RSA1_5.java","lines":[61,61],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/crypto/impl/RSA1_5.java","lines":[96,96],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"pkg:maven/org.mariadb/r2dbc-mariadb@1.4.2","file":"org/mariadb/r2dbc/message/client/Sha256PasswordPacket.java","lines":[65,65],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"pkg:maven/org.mariadb/r2dbc-mariadb@1.4.2","file":"org/mariadb/r2dbc/message/client/NativePasswordPacket.java","lines":[35,35],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.mariadb/r2dbc-mariadb@1.4.2","file":"org/mariadb/r2dbc/authentication/standard/ParsecPasswordPlugin.java","lines":[102,103],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.mariadb/r2dbc-mariadb@1.4.2","file":"org/mariadb/r2dbc/authentication/standard/Sha256PasswordPluginFlow.java","lines":[69,69],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"pkg:maven/io.asyncer/r2dbc-mysql@1.4.3","file":"io/asyncer/r2dbc/mysql/authentication/MySqlAuthProvider.java","lines":[168,168],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"pkg:maven/io.asyncer/r2dbc-mysql@1.4.3","file":"io/asyncer/r2dbc/mysql/authentication/MySqlAuthProvider.java","lines":[174,176],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"pkg:maven/org.postgresql/postgresql@42.7.14","file":"org/postgresql/util/MD5Digest.java","lines":[33,33],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.postgresql/postgresql@42.7.14","file":"org/postgresql/util/PasswordUtil.java","lines":[121,121],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/com.h2database/h2@2.5.252","file":"org/h2/security/CipherFactory.java","lines":[158,158],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"pkg:maven/com.h2database/h2@2.5.252","file":"org/h2/expression/function/HashFunction.java","lines":[137,137],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.eclipse.angus/angus-mail@2.0.5","file":"org/eclipse/angus/mail/smtp/DigestMD5.java","lines":[78,78],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.eclipse.angus/angus-mail@2.0.5","file":"org/eclipse/angus/mail/pop3/Protocol.java","lines":[427,427],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.eclipse.angus/angus-mail@2.0.5","file":"org/eclipse/angus/mail/auth/Ntlm.java","lines":[224,224],"algorithm":"HMAC-MD5","what":"mac","verdict":"unreachable"},
{"component":"pkg:maven/io.netty/netty-handler@4.2.20.Final","file":"io/netty/handler/ssl/SslContext.java","lines":[1307,1313],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"pkg:maven/io.netty/netty-handler@4.2.20.Final","file":"io/netty/handler/ssl/util/SelfSignedCertificate.java","lines":[488,488],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:maven/io.netty/netty-handler@4.2.20.Final","file":"io/netty/handler/ssl/util/FingerprintTrustManagerFactory.java","lines":[201,201],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/ch.qos.logback/logback-core@1.6.6","file":"ch/qos/logback/core/util/MD5Util.java","lines":[29,29],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework/spring-core@7.1.0","file":"org/springframework/util/DigestUtils.java","lines":[115,115],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework.boot/spring-boot@4.2.0","file":"org/springframework/boot/system/ApplicationTemp.java","lines":[197,197],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework.boot/spring-boot@4.2.0","file":"org/springframework/boot/ssl/pem/PemPrivateKeyParser.java","lines":[243,252],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework.security/spring-security-web@7.2.0","file":"org/springframework/security/web/authentication/www/DigestAuthUtils.java","lines":[183,183],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework.security/spring-security-web@7.2.0","file":"org/springframework/security/web/authentication/password/HaveIBeenPwnedRestApiPasswordChecker.java","lines":[107,107],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework.security/spring-security-web@7.2.0","file":"org/springframework/security/web/authentication/password/HaveIBeenPwnedRestApiReactivePasswordChecker.java","lines":[102,102],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework.security/spring-security-crypto@7.2.0","file":"org/springframework/security/crypto/password/LdapShaPasswordEncoder.java","lines":[113,113],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework.security/spring-security-crypto@7.2.0","file":"org/springframework/security/crypto/encrypt/RsaKeyHelper.java","lines":[156,156],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework.security/spring-security-crypto@7.2.0","file":"org/springframework/security/crypto/encrypt/KeyStoreKeyFactory.java","lines":[91,91],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework.security/spring-security-core@7.2.0","file":"org/springframework/security/converter/RsaKeyConverters.java","lines":[154,154],"algorithm":"RSA","what":"key","verdict":"unreachable"}
]}
```