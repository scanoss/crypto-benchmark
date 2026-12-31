I found 38 uses in the dependencies, but this list is not exhaustive. Only 5 are reachable from `run.halo.app.Application`. I traced most of these by reading the code. I did not follow the Spring reflection and auto-configuration paths in full, and I only sampled Bouncy Castle (listed as unreachable below).

**Reachable**
- The app generates its JWT key with nimbus's `RSAKeyGenerator`, which calls `KeyPairGenerator.getInstance("RSA")` (`RsaKeyService`). That is RSA key generation.
- The app verifies JWTs through `NimbusReactiveJwtDecoder` and `RSAKey` with RS256. That reaches nimbus's `RSASSA.getSignerAndVerifier`, a `Signature.getInstance` call for RSA.
- Netty's `WebSocketUtil.sha1` is called for the WebSocket handshake. The app registers WebSocket endpoints, and I inferred the handshake call path rather than tracing it.
- Angus Mail's SMTP `DigestMD5` is one of the authentication mechanisms the app's mail sender can choose, but only if the mail server offers it. This is the least certain verdict in the list.

**Unreachable**
- **Database drivers:** the app's default database is H2. The Postgres, MariaDB and MySQL drivers are only used if the configuration selects them. Their auth code (RSA-OAEP with SHA-1, SHA-1 native password, Ed25519 Parsec, Postgres MD5) never runs by default.
- **H2:** the SQL `HASH` function and the TLS server RSA code.
- **Spring and Logback:**
  - `ApplicationTemp` is only used by the servlet session store, and this app is WebFlux.
  - Logback's MD5 runs only on the HTTP configuration-change check.
  - Spring Boot's PEM and certificate parsers need SSL bundles, which the app doesn't configure.
  - Digest authentication, the Have I Been Pwned (HIBP) checker, `LdapShaPasswordEncoder` and `ContentVersionStrategy` are never wired in.
- **Others:** the nimbus ECDSA signature code, Angus POP3 MD5, Netty's legacy MD5, and the Bouncy Castle uses. The app only uses Bouncy Castle for AES-GCM.

```json
{"claims": [
{"component":"com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/jwk/gen/RSAKeyGenerator.java","lines":[85,93],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/crypto/impl/RSASSA.java","lines":[133,137],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"io.netty/netty-codec-http@4.2.20.Final","file":"io/netty/handler/codec/http/websocketx/WebSocketUtil.java","lines":[52,52],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"org.eclipse.angus/angus-mail@2.0.5","file":"org/eclipse/angus/mail/smtp/DigestMD5.java","lines":[78,78],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"io.netty/netty-codec-http@4.2.20.Final","file":"io/netty/handler/codec/http/websocketx/WebSocketUtil.java","lines":[37,37],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/crypto/impl/ECDSA.java","lines":[127,131],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"org.eclipse.angus/angus-mail@2.0.5","file":"org/eclipse/angus/mail/pop3/Protocol.java","lines":[427,427],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.mariadb/r2dbc-mariadb@1.4.2","file":"org/mariadb/r2dbc/message/client/Sha256PasswordPacket.java","lines":[65,65],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"org.mariadb/r2dbc-mariadb@1.4.2","file":"org/mariadb/r2dbc/authentication/standard/Sha256PasswordPluginFlow.java","lines":[69,69],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"org.mariadb/r2dbc-mariadb@1.4.2","file":"org/mariadb/r2dbc/message/client/NativePasswordPacket.java","lines":[35,35],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"org.mariadb/r2dbc-mariadb@1.4.2","file":"org/mariadb/r2dbc/authentication/standard/ParsecPasswordPlugin.java","lines":[102,103],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"org.mariadb/r2dbc-mariadb@1.4.2","file":"org/mariadb/r2dbc/authentication/standard/ParsecPasswordPlugin.java","lines":[107,108],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"io.asyncer/r2dbc-mysql@1.4.3","file":"io/asyncer/r2dbc/mysql/authentication/MySqlAuthProvider.java","lines":[168,168],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"io.asyncer/r2dbc-mysql@1.4.3","file":"io/asyncer/r2dbc/mysql/authentication/MySqlAuthProvider.java","lines":[174,176],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"io.asyncer/r2dbc-mysql@1.4.3","file":"io/asyncer/r2dbc/mysql/authentication/AuthUtils.java","lines":[70,70],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"org.postgresql/postgresql@42.7.14","file":"org/postgresql/util/MD5Digest.java","lines":[33,33],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.postgresql/postgresql@42.7.14","file":"org/postgresql/util/PasswordUtil.java","lines":[121,121],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"com.h2database/h2@2.5.252","file":"org/h2/expression/function/HashFunction.java","lines":[119,119],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"com.h2database/h2@2.5.252","file":"org/h2/expression/function/HashFunction.java","lines":[137,137],"algorithm":"unknown","what":"hash","verdict":"unreachable"},
{"component":"com.h2database/h2@2.5.252","file":"org/h2/security/CipherFactory.java","lines":[158,158],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"ch.qos.logback/logback-core@1.6.6","file":"ch/qos/logback/core/util/MD5Util.java","lines":[29,29],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.springframework.boot/spring-boot@4.2.0","file":"org/springframework/boot/system/ApplicationTemp.java","lines":[197,197],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"org.springframework.boot/spring-boot@4.2.0","file":"org/springframework/boot/ssl/pem/PemPrivateKeyParser.java","lines":[243,243],"algorithm":"unknown","what":"key","verdict":"unreachable"},
{"component":"org.springframework.boot/spring-boot@4.2.0","file":"org/springframework/boot/ssl/pem/PemPrivateKeyParser.java","lines":[252,252],"algorithm":"unknown","what":"key","verdict":"unreachable"},
{"component":"org.springframework.boot/spring-boot-autoconfigure@4.2.0","file":"org/springframework/boot/autoconfigure/ssl/CertificateMatcher.java","lines":[54,54],"algorithm":"unknown","what":"signature","verdict":"unreachable"},
{"component":"org.springframework/spring-webflux@7.1.0","file":"org/springframework/web/reactive/resource/ContentVersionStrategy.java","lines":[52,52],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.springframework.security/spring-security-web@7.2.0","file":"org/springframework/security/web/authentication/www/DigestAuthUtils.java","lines":[183,183],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.springframework.security/spring-security-web@7.2.0","file":"org/springframework/security/web/authentication/password/HaveIBeenPwnedRestApiPasswordChecker.java","lines":[107,107],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"org.springframework.security/spring-security-web@7.2.0","file":"org/springframework/security/web/authentication/password/HaveIBeenPwnedRestApiReactivePasswordChecker.java","lines":[102,102],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"org.springframework.security/spring-security-crypto@7.2.0","file":"org/springframework/security/crypto/password/LdapShaPasswordEncoder.java","lines":[113,113],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"org.bouncycastle/bcpkix-jdk18on@1.86","file":"org/bouncycastle/cert/jcajce/JcaX509ExtensionUtils.java","lines":[55,55],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"org.bouncycastle/bcpkix-jdk18on@1.86","file":"org/bouncycastle/pkix/jcajce/CertPathValidatorUtilities.java","lines":[536,536],"algorithm":"DSA","what":"key","verdict":"unreachable"},
{"component":"org.bouncycastle/bcpkix-jdk18on@1.86","file":"org/bouncycastle/pkix/jcajce/RevocationUtilities.java","lines":[498,498],"algorithm":"DSA","what":"key","verdict":"unreachable"},
{"component":"org.bouncycastle/bcpkix-jdk18on@1.86","file":"org/bouncycastle/openssl/jcajce/JcaPEMKeyConverter.java","lines":[149,149],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"org.bouncycastle/bcpkix-jdk18on@1.86","file":"org/bouncycastle/eac/jcajce/JcaPublicKeyConverter.java","lines":[65,65],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"org.bouncycastle/bcpkix-jdk18on@1.86","file":"org/bouncycastle/eac/jcajce/JcaPublicKeyConverter.java","lines":[90,90],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/x509/CertPathValidatorUtilities.java","lines":[598,598],"algorithm":"DSA","what":"key","verdict":"unreachable"}
]}
```