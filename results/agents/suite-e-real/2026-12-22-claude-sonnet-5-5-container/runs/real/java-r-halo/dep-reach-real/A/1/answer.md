I found 55 uses in the dependencies. Only 4 are reached from `run.halo.app.Application.main`, and the other 51 are never called. I read the source but did not build a call graph, so reachability is my own tracing of the code paths.

**Reached from the entry point**
- **RSA key generation:** `RsaKeyService` in the app creates a 4096-bit RSA key with nimbus `RSAKeyGenerator`, which calls `KeyPairGenerator.getInstance("RSA")` (lines 85–100).
- **RSA signature check:** `TokenSecurityConfigurer` builds `NimbusReactiveJwtDecoder.withJwkSource(...)`, which defaults to RS256. Token verification then goes through `RSASSAVerifier`, which calls `RSASSA.getSignerAndVerifier` and `Signature.getInstance`.
- **MD5 in SMTP login:** the app sends mail through JavaMail, and angus-mail's `DigestMD5Authenticator` is registered in `SMTPTransport` and is in the default mechanism list. It calls `MessageDigest.getInstance("MD5")`. This is the weakest of the four calls, because it only runs if the server picks DIGEST-MD5.

**Never called**
- **nimbus-jose-jwt:** the EC/ECDH paths and the RSA signer, RSA1_5 and RSA-OAEP code are never called. The decoder only accepts RS256, so `ECDSAVerifier` is never built, and the app never signs or encrypts JWTs.
- **Spring Boot, Spring Security, Spring core and web:**
  - SSL bundles (`CertificateMatcher`, `PemPrivateKeyParser`).
  - `ApplicationTemp`, which only the servlet stack calls.
  - Digest auth, the HaveIBeenPwned check and the RSA helper.
  - The MD5 ETag and content-version code.
  - The app defines its own password encoder (argon2 and bcrypt), so the default factory's MD5 and SHA-1 encoders are never built.
- **Database drivers:** the app's default config uses H2, and the MySQL, MariaDB and PostgreSQL drivers only load through the profile files. If you deploy with one of those profiles, their RSA, SHA-1, MD5 and Ed25519 calls become reachable. I did not trace that path.
- **H2:** the SQL `HASH` function and the RSA code used for its TLS server are never called.
- **Netty:** private-key parsing, self-signed certificates, the fingerprint trust manager and the delegating private-key signer are never called.
- **Logback, commons-io, guava and the other mail protocols:** the logback MD5 check only runs for HTTP-watched config. Nothing calls commons-io's MD5 stream or guava's `md5()` and `sha1()`. POP3 APOP is unused.
- **BouncyCastle:** the app only uses it for AES-GCM backup encryption. I listed only the explicit JCA calls in bcpkix. I did not list the RSA, EC, MD5 and SHA-1 implementations inside BouncyCastle itself.

I left out HMAC-SHA1 in `two-factor-auth` (TOTP, which is reachable) because it is a MAC rather than a bare SHA-1 hash. I also left out SHA-256, SHA-512 and AES uses.

```json
{"claims": [
{"component":"com.nimbusds:nimbus-jose-jwt","file":"com/nimbusds/jose/jwk/gen/RSAKeyGenerator.java","lines":[85,100],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"com.nimbusds:nimbus-jose-jwt","file":"com/nimbusds/jose/crypto/impl/RSASSA.java","lines":[132,137],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"com.nimbusds:nimbus-jose-jwt","file":"com/nimbusds/jose/crypto/RSASSAVerifier.java","lines":[162,170],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"org.eclipse.angus:angus-mail","file":"org/eclipse/angus/mail/smtp/DigestMD5.java","lines":[78,78],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"com.nimbusds:nimbus-jose-jwt","file":"com/nimbusds/jose/crypto/RSASSASigner.java","lines":[280,294],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"com.nimbusds:nimbus-jose-jwt","file":"com/nimbusds/jose/crypto/impl/ECDSA.java","lines":[126,131],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"com.nimbusds:nimbus-jose-jwt","file":"com/nimbusds/jose/crypto/ECDHEncrypter.java","lines":[252,258],"algorithm":"ECDH","what":"key-generation","verdict":"unreachable"},
{"component":"com.nimbusds:nimbus-jose-jwt","file":"com/nimbusds/jose/crypto/ECDH1PUEncrypter.java","lines":[262,268],"algorithm":"ECDH","what":"key-generation","verdict":"unreachable"},
{"component":"com.nimbusds:nimbus-jose-jwt","file":"com/nimbusds/jose/crypto/impl/ECDH.java","lines":[167,167],"algorithm":"ECDH","what":"key-exchange","verdict":"unreachable"},
{"component":"com.nimbusds:nimbus-jose-jwt","file":"com/nimbusds/jose/crypto/impl/RSA1_5.java","lines":[61,61],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"com.nimbusds:nimbus-jose-jwt","file":"com/nimbusds/jose/crypto/impl/RSA1_5.java","lines":[96,96],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"com.nimbusds:nimbus-jose-jwt","file":"com/nimbusds/jose/crypto/impl/RSA_OAEP.java","lines":[71,71],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"com.nimbusds:nimbus-jose-jwt","file":"com/nimbusds/jose/crypto/impl/RSA_OAEP.java","lines":[113,113],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"com.nimbusds:nimbus-jose-jwt","file":"com/nimbusds/jose/crypto/impl/RSA_OAEP_SHA2.java","lines":[135,135],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"com.nimbusds:nimbus-jose-jwt","file":"com/nimbusds/jose/crypto/impl/RSA_OAEP_SHA2.java","lines":[205,205],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"org.springframework.boot:spring-boot","file":"org/springframework/boot/system/ApplicationTemp.java","lines":[197,197],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"org.springframework.boot:spring-boot-autoconfigure","file":"org/springframework/boot/autoconfigure/ssl/CertificateMatcher.java","lines":[54,54],"algorithm":"unknown","what":"signature","verdict":"unreachable"},
{"component":"org.springframework.boot:spring-boot","file":"org/springframework/boot/ssl/pem/PemPrivateKeyParser.java","lines":[243,243],"algorithm":"unknown","what":"key","verdict":"unreachable"},
{"component":"org.springframework.boot:spring-boot","file":"org/springframework/boot/ssl/pem/PemPrivateKeyParser.java","lines":[252,252],"algorithm":"unknown","what":"key","verdict":"unreachable"},
{"component":"org.springframework:spring-webflux","file":"org/springframework/web/reactive/resource/ContentVersionStrategy.java","lines":[52,52],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.springframework:spring-web","file":"org/springframework/web/filter/ShallowEtagHeaderFilter.java","lines":[178,178],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.springframework.security:spring-security-crypto","file":"org/springframework/security/crypto/encrypt/RsaKeyHelper.java","lines":[156,158],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"org.springframework.security:spring-security-web","file":"org/springframework/security/web/authentication/www/DigestAuthUtils.java","lines":[183,183],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.springframework.security:spring-security-web","file":"org/springframework/security/web/authentication/password/HaveIBeenPwnedRestApiPasswordChecker.java","lines":[107,107],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"org.springframework.security:spring-security-web","file":"org/springframework/security/web/authentication/password/HaveIBeenPwnedRestApiReactivePasswordChecker.java","lines":[102,102],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"ch.qos.logback:logback-core","file":"ch/qos/logback/core/util/MD5Util.java","lines":[29,29],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"com.google.guava:guava","file":"com/google/common/hash/Hashing.java","lines":[239,239],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"com.google.guava:guava","file":"com/google/common/hash/Hashing.java","lines":[260,260],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"com.h2database:h2","file":"org/h2/expression/function/HashFunction.java","lines":[119,119],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"com.h2database:h2","file":"org/h2/security/CipherFactory.java","lines":[158,158],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"org.eclipse.angus:angus-mail","file":"org/eclipse/angus/mail/pop3/Protocol.java","lines":[427,427],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"commons-io:commons-io","file":"org/apache/commons/io/input/MessageDigestCalculatingInputStream.java","lines":[198,198],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.mariadb:r2dbc-mariadb","file":"org/mariadb/r2dbc/message/client/Sha256PasswordPacket.java","lines":[65,65],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"org.mariadb:r2dbc-mariadb","file":"org/mariadb/r2dbc/message/client/NativePasswordPacket.java","lines":[35,35],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"org.mariadb:r2dbc-mariadb","file":"org/mariadb/r2dbc/authentication/standard/ParsecPasswordPlugin.java","lines":[102,103],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"org.mariadb:r2dbc-mariadb","file":"org/mariadb/r2dbc/authentication/standard/Sha256PasswordPluginFlow.java","lines":[69,69],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"io.asyncer:r2dbc-mysql","file":"io/asyncer/r2dbc/mysql/authentication/MySqlAuthProvider.java","lines":[168,168],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"io.asyncer:r2dbc-mysql","file":"io/asyncer/r2dbc/mysql/authentication/MySqlAuthProvider.java","lines":[172,178],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"io.asyncer:r2dbc-mysql","file":"io/asyncer/r2dbc/mysql/authentication/MySqlNativeAuthProvider.java","lines":[57,57],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"org.postgresql:postgresql","file":"org/postgresql/util/MD5Digest.java","lines":[33,33],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.postgresql:postgresql","file":"org/postgresql/util/PasswordUtil.java","lines":[121,121],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.postgresql:r2dbc-postgresql","file":"io/r2dbc/postgresql/authentication/PasswordAuthenticationHandler.java","lines":[78,78],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.postgresql:r2dbc-postgresql","file":"io/r2dbc/postgresql/authentication/PasswordAuthenticationHandler.java","lines":[82,82],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"io.netty:netty-handler","file":"io/netty/handler/ssl/SslContext.java","lines":[1307,1307],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"io.netty:netty-handler","file":"io/netty/handler/ssl/SslContext.java","lines":[1310,1310],"algorithm":"DSA","what":"key","verdict":"unreachable"},
{"component":"io.netty:netty-handler","file":"io/netty/handler/ssl/SslContext.java","lines":[1313,1313],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"io.netty:netty-handler","file":"io/netty/handler/ssl/util/SelfSignedCertificate.java","lines":[488,488],"algorithm":"unknown","what":"key-generation","verdict":"unreachable"},
{"component":"io.netty:netty-handler","file":"io/netty/handler/ssl/util/FingerprintTrustManagerFactory.java","lines":[201,201],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"io.netty:netty-handler","file":"io/netty/handler/ssl/JdkDelegatingPrivateKeyMethod.java","lines":[159,159],"algorithm":"unknown","what":"signature","verdict":"unreachable"},
{"component":"org.bouncycastle:bcpkix-jdk18on","file":"org/bouncycastle/cert/jcajce/JcaX509ExtensionUtils.java","lines":[55,55],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"org.bouncycastle:bcpkix-jdk18on","file":"org/bouncycastle/mozilla/SignedPublicKeyAndChallenge.java","lines":[135,139],"algorithm":"unknown","what":"signature","verdict":"unreachable"}
]}
```