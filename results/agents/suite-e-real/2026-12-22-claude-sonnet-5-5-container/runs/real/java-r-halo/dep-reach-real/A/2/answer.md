The application reaches RSA in one dependency, nimbus-jose-jwt. It reaches none of the other uses I found, though I did not trace every dependency exhaustively. No DSA, EC, Ed25519, X25519, MD5 or SHA-1 use has a call path from `run.halo.app.Application`.

This is a targeted audit, not a full call-graph trace. I grepped the dependency sources for JCA calls and read the call paths for the ones that matter. I did not enumerate the thousands of BouncyCastle (`bcprov`, `bcpkix`, `bcutil`) internals, which hold no reachable uses I could find.

**Reachable**
- **`RSAKeyGenerator.generate`** (nimbus-jose-jwt). `RsaKeyService.afterPropertiesSet` calls `getRsaKeyPairOrCreate`, which calls `new RSAKeyGenerator(4096).generate()` on the first start. This runs `KeyPairGenerator.getInstance("RSA")`.
- **`RSASSA.getSignerAndVerifier`** (nimbus-jose-jwt). `TokenSecurityConfigurer` builds a `NimbusReactiveJwtDecoder` from the RSA JWK, which verifies RS256 tokens with `Signature.getInstance(...)`.

**Unreachable**
- **Database drivers:** `postgresql`, `r2dbc-mariadb` and `r2dbc-mysql` are `runtimeOnly` and only discovered through the R2DBC service loader. The default URL is H2, so I found no static call path from `main`. If you count configuring the Postgres, MariaDB or MySQL profiles as a path, those uses become reachable. The affected claims are the Postgres MD5, MariaDB SHA-1 and RSA, and MySQL RSA ones.
- **`ApplicationTemp` SHA-1:** its only caller is the servlet `SessionStoreDirectory`, and Halo is a reactive (WebFlux) application.
- **Logback `MD5Util`:** its only caller is the configuration-watch hash in `ConfigurationWatchList`, which I did not find in use.
- **Spring WebFlux `ContentVersionStrategy` MD5:** it runs only if the resource chain is enabled, and I found no such setting in the app.
- **Mail (`angus-mail`):** DIGEST-MD5 and POP3 APOP are only used when the server asks for those authentication methods.
- **Netty WebSocket handshake:** the app does not use WebSockets.
- **BouncyCastle:** the app only uses AES-GCM from it, so the DSA and SHA-1 calls I listed are unreachable.
- **h2 `CipherFactory`:** this is the RSA key parsing for H2's own TLS server.
- **nimbus `ECDHEncrypter` EC key generation:** the app uses neither JWE nor ECDH.

```json
{"claims": [
{"component": "com.nimbusds/nimbus-jose-jwt@10.9.1", "file": "com/nimbusds/jose/jwk/gen/RSAKeyGenerator.java", "lines": [85, 93], "algorithm": "RSA", "what": "key-generation", "verdict": "reachable"},
{"component": "com.nimbusds/nimbus-jose-jwt@10.9.1", "file": "com/nimbusds/jose/crypto/impl/RSASSA.java", "lines": [132, 137], "algorithm": "RSA", "what": "signature", "verdict": "reachable"},
{"component": "com.nimbusds/nimbus-jose-jwt@10.9.1", "file": "com/nimbusds/jose/crypto/ECDHEncrypter.java", "lines": [255, 257], "algorithm": "ECDH", "what": "key-generation", "verdict": "unreachable"},
{"component": "org.postgresql/postgresql@42.7.14", "file": "org/postgresql/util/MD5Digest.java", "lines": [33, 33], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "org.postgresql/postgresql@42.7.14", "file": "org/postgresql/util/PasswordUtil.java", "lines": [121, 121], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "org.mariadb/r2dbc-mariadb@1.4.2", "file": "org/mariadb/r2dbc/message/client/NativePasswordPacket.java", "lines": [35, 35], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "org.mariadb/r2dbc-mariadb@1.4.2", "file": "org/mariadb/r2dbc/message/client/Sha256PasswordPacket.java", "lines": [65, 65], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "unreachable"},
{"component": "org.mariadb/r2dbc-mariadb@1.4.2", "file": "org/mariadb/r2dbc/authentication/standard/Sha256PasswordPluginFlow.java", "lines": [69, 69], "algorithm": "RSA", "what": "key", "verdict": "unreachable"},
{"component": "org.mariadb/r2dbc-mariadb@1.4.2", "file": "org/mariadb/r2dbc/authentication/standard/ParsecPasswordPlugin.java", "lines": [102, 103], "algorithm": "Ed25519", "what": "signature", "verdict": "unreachable"},
{"component": "io.asyncer/r2dbc-mysql@1.4.3", "file": "io/asyncer/r2dbc/mysql/authentication/MySqlAuthProvider.java", "lines": [168, 168], "algorithm": "RSA", "what": "key", "verdict": "unreachable"},
{"component": "io.asyncer/r2dbc-mysql@1.4.3", "file": "io/asyncer/r2dbc/mysql/authentication/MySqlAuthProvider.java", "lines": [174, 176], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "unreachable"},
{"component": "ch.qos.logback/logback-core@1.6.6", "file": "ch/qos/logback/core/util/MD5Util.java", "lines": [29, 29], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "org.springframework.boot/spring-boot@4.2.0", "file": "org/springframework/boot/system/ApplicationTemp.java", "lines": [197, 197], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "org.springframework/spring-webflux@7.1.0", "file": "org/springframework/web/reactive/resource/ContentVersionStrategy.java", "lines": [52, 52], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "org.eclipse.angus/angus-mail@2.0.5", "file": "org/eclipse/angus/mail/smtp/DigestMD5.java", "lines": [78, 78], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "org.eclipse.angus/angus-mail@2.0.5", "file": "org/eclipse/angus/mail/pop3/Protocol.java", "lines": [427, 427], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "io.netty/netty-codec-http@4.2.20.Final", "file": "io/netty/handler/codec/http/websocketx/WebSocketUtil.java", "lines": [37, 37], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "io.netty/netty-codec-http@4.2.20.Final", "file": "io/netty/handler/codec/http/websocketx/WebSocketUtil.java", "lines": [52, 52], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "com.h2database/h2@2.5.252", "file": "org/h2/security/CipherFactory.java", "lines": [158, 158], "algorithm": "RSA", "what": "key", "verdict": "unreachable"},
{"component": "org.bouncycastle/bcpkix-jdk18on@1.86", "file": "org/bouncycastle/cert/jcajce/JcaX509ExtensionUtils.java", "lines": [55, 55], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "org.bouncycastle/bcpkix-jdk18on@1.86", "file": "org/bouncycastle/pkix/jcajce/CertPathValidatorUtilities.java", "lines": [536, 536], "algorithm": "DSA", "what": "key", "verdict": "unreachable"},
{"component": "org.bouncycastle/bcprov-jdk18on@1.86", "file": "org/bouncycastle/x509/CertPathValidatorUtilities.java", "lines": [598, 598], "algorithm": "DSA", "what": "key", "verdict": "unreachable"}
]}
```