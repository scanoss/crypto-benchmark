I traced the application's own use of crypto and checked the dependency call sites that use RSA, EC, DSA, MD5 or SHA-1. I did not enumerate BouncyCastle, so the list below is incomplete. The `reachable` and `unreachable` verdicts are my judgement from reading the source, not a computed call graph.

**Reachable**
- **RSA key generation and parsing:** `RsaKeyService` calls `RSAKeyGenerator(4096).generate()`, then `toRSAPublicKey()` and `toRSAPrivateKey()` in nimbus-jose-jwt. The `RSAKeyGenerator` line 93 and the two `RSAKey` `KeyFactory` lines are therefore reachable.
- **RSA JWT verification:** `TokenSecurityConfigurer` builds `NimbusReactiveJwtDecoder.withJwkSource`, and the key is RS256. That reaches `RSASSA` `Signature.getInstance`.
- **TOTP:** `DefaultTotpAuthService` calls `validateCurrentNumber`, which computes HMAC-SHA1 in two-factor-auth.
- **WebSocket handshake:** the app uses WebSockets, so Netty's `WebSocketUtil.sha1` runs for the RFC 6455 handshake.
- **SMTP auth (conditional):** the app sends mail through angus-mail. SMTP authentication can reach the DIGEST-MD5 and NTLM authenticators, but only if the server offers those mechanisms.

**Unreachable**
- **`JwtProperties`:** nothing instantiates it, so `RsaKeyConverters` is never called.
- **Netty:** the MD5 path in `WebSocketUtil` is only used by the draft-00 handshake. The TLS key parsing and self-signed certificate code in Netty is not reached either.
- **nimbus-jose-jwt:** the EC, ECDH, RSA1_5, PEM parser and SHA-1 thumbprint code is not reached. Only the RSA RS256 path is.
- **Spring and Boot:** `ApplicationTemp` is only used by the servlet session store, and the app is reactive. The Spring Security digest-auth, HaveIBeenPwned and RSA helper classes are not used, and the app has its own remember-me implementation.
- **Logback:** the MD5 hash is only for URL-change detection.
- **angus-mail POP3:** the app doesn't use it.
- **H2:** the RSA code is only for its SSL mode.
- **Database drivers:** the default database is H2. The Postgres, MySQL and MariaDB drivers are only chosen by profile, so I treat their MD5, SHA-1 and RSA code as unreachable. The Ed25519 code in the MariaDB driver falls under this too.
- **BouncyCastle:** the app only imports `AESEngine`, `GCMBlockCipher`, `AEADParameters` and `KeyParameter`. I found no path to its RSA, EC, DSA, MD5 or SHA-1 code, but I did not list those call sites.

```json
{"claims": [
{"component": "com.nimbusds/nimbus-jose-jwt@10.9.1", "file": "com/nimbusds/jose/jwk/gen/RSAKeyGenerator.java", "lines": [93, 93], "algorithm": "RSA", "what": "key-generation", "verdict": "reachable"},
{"component": "com.nimbusds/nimbus-jose-jwt@10.9.1", "file": "com/nimbusds/jose/jwk/RSAKey.java", "lines": [2811, 2811], "algorithm": "RSA", "what": "key", "verdict": "reachable"},
{"component": "com.nimbusds/nimbus-jose-jwt@10.9.1", "file": "com/nimbusds/jose/jwk/RSAKey.java", "lines": [2899, 2899], "algorithm": "RSA", "what": "key", "verdict": "reachable"},
{"component": "com.nimbusds/nimbus-jose-jwt@10.9.1", "file": "com/nimbusds/jose/crypto/impl/RSASSA.java", "lines": [134, 136], "algorithm": "RSA", "what": "signature", "verdict": "reachable"},
{"component": "com.j256.two-factor-auth/two-factor-auth@1.3", "file": "com/j256/twofactorauth/TimeBasedOneTimePasswordUtil.java", "lines": [559, 559], "algorithm": "SHA-1", "what": "mac", "verdict": "reachable"},
{"component": "io.netty/netty-codec-http@4.2.20.Final", "file": "io/netty/handler/codec/http/websocketx/WebSocketUtil.java", "lines": [52, 52], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "org.eclipse.angus/angus-mail@2.0.5", "file": "org/eclipse/angus/mail/smtp/DigestMD5.java", "lines": [78, 78], "algorithm": "MD5", "what": "hash", "verdict": "reachable"},
{"component": "org.eclipse.angus/angus-mail@2.0.5", "file": "org/eclipse/angus/mail/auth/Ntlm.java", "lines": [224, 224], "algorithm": "MD5", "what": "mac", "verdict": "reachable"},
{"component": "io.netty/netty-codec-http@4.2.20.Final", "file": "io/netty/handler/codec/http/websocketx/WebSocketUtil.java", "lines": [37, 37], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "org.eclipse.angus/angus-mail@2.0.5", "file": "org/eclipse/angus/mail/pop3/Protocol.java", "lines": [427, 427], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "org.springframework.security/spring-security-core@7.2.0", "file": "org/springframework/security/converter/RsaKeyConverters.java", "lines": [154, 154], "algorithm": "RSA", "what": "key", "verdict": "unreachable"},
{"component": "org.springframework.boot/spring-boot@4.2.0", "file": "org/springframework/boot/system/ApplicationTemp.java", "lines": [197, 197], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "ch.qos.logback/logback-core@1.6.6", "file": "ch/qos/logback/core/util/MD5Util.java", "lines": [29, 29], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "org.springframework.security/spring-security-web@7.2.0", "file": "org/springframework/security/web/authentication/www/DigestAuthUtils.java", "lines": [183, 183], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "org.springframework.security/spring-security-web@7.2.0", "file": "org/springframework/security/web/authentication/password/HaveIBeenPwnedRestApiReactivePasswordChecker.java", "lines": [102, 102], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "org.springframework.security/spring-security-web@7.2.0", "file": "org/springframework/security/web/authentication/password/HaveIBeenPwnedRestApiPasswordChecker.java", "lines": [107, 107], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "org.springframework.security/spring-security-crypto@7.2.0", "file": "org/springframework/security/crypto/encrypt/RsaKeyHelper.java", "lines": [93, 93], "algorithm": "RSA", "what": "key", "verdict": "unreachable"},
{"component": "org.springframework.security/spring-security-crypto@7.2.0", "file": "org/springframework/security/crypto/encrypt/RsaKeyHelper.java", "lines": [156, 156], "algorithm": "RSA", "what": "key-generation", "verdict": "unreachable"},
{"component": "org.springframework.security/spring-security-crypto@7.2.0", "file": "org/springframework/security/crypto/encrypt/RsaKeyHelper.java", "lines": [249, 249], "algorithm": "RSA", "what": "key", "verdict": "unreachable"},
{"component": "org.springframework.security/spring-security-crypto@7.2.0", "file": "org/springframework/security/crypto/encrypt/KeyStoreKeyFactory.java", "lines": [91, 91], "algorithm": "RSA", "what": "key", "verdict": "unreachable"},
{"component": "com.nimbusds/nimbus-jose-jwt@10.9.1", "file": "com/nimbusds/jose/jwk/gen/ECKeyGenerator.java", "lines": [83, 83], "algorithm": "ECDSA", "what": "key-generation", "verdict": "unreachable"},
{"component": "com.nimbusds/nimbus-jose-jwt@10.9.1", "file": "com/nimbusds/jose/crypto/impl/ECDSA.java", "lines": [128, 130], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "com.nimbusds/nimbus-jose-jwt@10.9.1", "file": "com/nimbusds/jose/crypto/impl/ECDH.java", "lines": [167, 169], "algorithm": "ECDH", "what": "key-exchange", "verdict": "unreachable"},
{"component": "com.nimbusds/nimbus-jose-jwt@10.9.1", "file": "com/nimbusds/jose/crypto/ECDHEncrypter.java", "lines": [255, 257], "algorithm": "ECDH", "what": "key-generation", "verdict": "unreachable"},
{"component": "com.nimbusds/nimbus-jose-jwt@10.9.1", "file": "com/nimbusds/jose/jwk/ECKey.java", "lines": [1700, 1702], "algorithm": "ECDSA", "what": "key", "verdict": "unreachable"},
{"component": "com.nimbusds/nimbus-jose-jwt@10.9.1", "file": "com/nimbusds/jose/jwk/ECKey.java", "lines": [1767, 1769], "algorithm": "ECDSA", "what": "key", "verdict": "unreachable"},
{"component": "com.nimbusds/nimbus-jose-jwt@10.9.1", "file": "com/nimbusds/jose/crypto/impl/RSA1_5.java", "lines": [61, 61], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "unreachable"},
{"component": "com.nimbusds/nimbus-jose-jwt@10.9.1", "file": "com/nimbusds/jose/crypto/impl/RSA1_5.java", "lines": [96, 96], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "unreachable"},
{"component": "com.nimbusds/nimbus-jose-jwt@10.9.1", "file": "com/nimbusds/jose/jwk/PEMEncodedKeyParser.java", "lines": [146, 146], "algorithm": "RSA", "what": "key", "verdict": "unreachable"},
{"component": "com.nimbusds/nimbus-jose-jwt@10.9.1", "file": "com/nimbusds/jose/util/X509CertUtils.java", "lines": [280, 280], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "io.netty/netty-handler@4.2.20.Final", "file": "io/netty/handler/ssl/SslContext.java", "lines": [1307, 1307], "algorithm": "RSA", "what": "key", "verdict": "unreachable"},
{"component": "io.netty/netty-handler@4.2.20.Final", "file": "io/netty/handler/ssl/SslContext.java", "lines": [1310, 1310], "algorithm": "DSA", "what": "key", "verdict": "unreachable"},
{"component": "io.netty/netty-handler@4.2.20.Final", "file": "io/netty/handler/ssl/SslContext.java", "lines": [1313, 1313], "algorithm": "ECDSA", "what": "key", "verdict": "unreachable"},
{"component": "com.h2database/h2@2.5.252", "file": "org/h2/security/CipherFactory.java", "lines": [158, 158], "algorithm": "RSA", "what": "key", "verdict": "unreachable"},
{"component": "org.mariadb/r2dbc-mariadb@1.4.2", "file": "org/mariadb/r2dbc/message/client/Sha256PasswordPacket.java", "lines": [65, 65], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "unreachable"},
{"component": "org.mariadb/r2dbc-mariadb@1.4.2", "file": "org/mariadb/r2dbc/message/client/NativePasswordPacket.java", "lines": [35, 35], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "org.mariadb/r2dbc-mariadb@1.4.2", "file": "org/mariadb/r2dbc/authentication/standard/ParsecPasswordPlugin.java", "lines": [102, 103], "algorithm": "Ed25519", "what": "signature", "verdict": "unreachable"},
{"component": "org.mariadb/r2dbc-mariadb@1.4.2", "file": "org/mariadb/r2dbc/authentication/standard/Sha256PasswordPluginFlow.java", "lines": [69, 69], "algorithm": "RSA", "what": "key", "verdict": "unreachable"},
{"component": "io.asyncer/r2dbc-mysql@1.4.3", "file": "io/asyncer/r2dbc/mysql/authentication/MySqlAuthProvider.java", "lines": [168, 176], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "unreachable"},
{"component": "org.postgresql/postgresql@42.7.14", "file": "org/postgresql/util/MD5Digest.java", "lines": [33, 33], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "org.postgresql/postgresql@42.7.14", "file": "org/postgresql/util/PasswordUtil.java", "lines": [121, 121], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"}
]}
```