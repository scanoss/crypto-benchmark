I traced the RSA, DSA, elliptic-curve, MD5 and SHA-1 calls that the application's own code reaches. I did not trace every call path. The large Bouncy Castle code, the database drivers and most of the other libraries are not listed, and nothing was run.

**Reachable**
- **Own RSA key generation.** `RsaKeyService` calls `new RSAKeyGenerator(4096).generate()` in nimbus-jose-jwt. That reaches `KeyPairGenerator.getInstance("RSA")` at `RSAKeyGenerator.java` lines 89–93.
- **Key conversion.** The same class then calls `toRSAPublicKey()` and `toRSAPrivateKey()`. Those use `KeyFactory.getInstance("RSA")` at `RSAKey.java` lines 2811 and 2899.
- **JWT verification (RSA).** `TokenSecurityConfigurer` builds `NimbusReactiveJwtDecoder.withJwkSource`. Verification goes through `RSASSAVerifier` to `Signature.getInstance` in `RSASSA.java` lines 134–136. The RSA key is created with `JWSAlgorithm.RS256`, so this is RSA with SHA-256.
- **JWT verification (ECDSA).** `DefaultJWSVerifierFactory` can also build an `ECDSAVerifier` (`ECDSAVerifier.java` line 196, via `ECDSA.java` lines 128–130). The app's own key is RSA, so ECDSA is probably never exercised at runtime, but a static call path exists. I counted it as reachable.
- **WebSocket handshake SHA-1.** The app has WebSocket endpoints, so Netty's `WebSocketUtil.java` line 52 (`MessageDigest.getInstance("SHA1")`) is reached for the Sec-WebSocket-Accept value.

**Unreachable**
- **Netty WebSocket MD5.** `WebSocketUtil.java` line 37 is the draft-00 handshake only.
- **Servlet-only SHA-1.** `ApplicationTemp.java` line 197 is only reached from the servlet `SessionStoreDirectory`, and this application is reactive.
- **Elliptic-curve key parsing.** `ECKey.java` lines 1700, 1702, 1767 and 1769 are not called by the app's JWK handling.
- **Database driver hashes.** `MD5Digest.java` line 33 in the PostgreSQL driver and `NativePasswordPacket.java` line 35 (SHA-1) in the MariaDB driver. Only the driver's own authentication would call them. I did not confirm which database the app is configured to use.

```json
{"claims": [
{"component": "com.nimbusds/nimbus-jose-jwt@10.9.1", "file": "com/nimbusds/jose/jwk/gen/RSAKeyGenerator.java", "lines": [89, 93], "algorithm": "RSA", "what": "key-generation", "verdict": "reachable"},
{"component": "com.nimbusds/nimbus-jose-jwt@10.9.1", "file": "com/nimbusds/jose/jwk/RSAKey.java", "lines": [2811, 2811], "algorithm": "RSA", "what": "key", "verdict": "reachable"},
{"component": "com.nimbusds/nimbus-jose-jwt@10.9.1", "file": "com/nimbusds/jose/jwk/RSAKey.java", "lines": [2899, 2899], "algorithm": "RSA", "what": "key", "verdict": "reachable"},
{"component": "com.nimbusds/nimbus-jose-jwt@10.9.1", "file": "com/nimbusds/jose/crypto/impl/RSASSA.java", "lines": [134, 136], "algorithm": "RSA", "what": "signature", "verdict": "reachable"},
{"component": "com.nimbusds/nimbus-jose-jwt@10.9.1", "file": "com/nimbusds/jose/crypto/impl/ECDSA.java", "lines": [128, 130], "algorithm": "ECDSA", "what": "signature", "verdict": "reachable"},
{"component": "io.netty/netty-codec-http@4.2.20.Final", "file": "io/netty/handler/codec/http/websocketx/WebSocketUtil.java", "lines": [52, 52], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "io.netty/netty-codec-http@4.2.20.Final", "file": "io/netty/handler/codec/http/websocketx/WebSocketUtil.java", "lines": [37, 37], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "org.springframework.boot/spring-boot@4.2.0", "file": "org/springframework/boot/system/ApplicationTemp.java", "lines": [197, 197], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "com.nimbusds/nimbus-jose-jwt@10.9.1", "file": "com/nimbusds/jose/jwk/ECKey.java", "lines": [1700, 1702], "algorithm": "ECDSA", "what": "key", "verdict": "unreachable"},
{"component": "com.nimbusds/nimbus-jose-jwt@10.9.1", "file": "com/nimbusds/jose/jwk/ECKey.java", "lines": [1767, 1769], "algorithm": "ECDSA", "what": "key", "verdict": "unreachable"},
{"component": "org.postgresql/postgresql@42.7.14", "file": "org/postgresql/util/MD5Digest.java", "lines": [33, 33], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "org.mariadb/r2dbc-mariadb@1.4.2", "file": "org/mariadb/r2dbc/message/client/NativePasswordPacket.java", "lines": [35, 35], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```