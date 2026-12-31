This is a partial audit, not a complete one. I found the uses by grepping the dependency sources, then checked callers by hand for only some of them. Reachability is my judgement from those caller checks. I did not build a full call graph from `Conductor.main`, so verdicts marked "reachable" for database drivers, Google auth and similar code assume the configured modules are active.

**Reachable**
- **spring-boot `ApplicationTemp.java:204`** uses SHA-1 to hash the application's home directory and class path. It is called from `SessionStoreDirectory`, which Tomcat servlet session setup uses at startup.
- **postgresql `MD5Digest.java:33`** computes MD5 for password authentication. `ConnectionFactoryImpl:875` calls it, and the app depends on the postgres driver and the postgres persistence modules.
- **mysql-connector-j `Security.java:90`** uses SHA-1 in `scramble411` for native-password authentication. `MysqlNativePasswordPlugin` calls it.
- **mysql-connector-j `ExportControlled.java:255`** parses an RSA public key. `Sha256PasswordPlugin:179` calls `encryptWithRSAPublicKey`, which uses it for RSA password encryption.
- **mysql-connector-j `CachingSha2PasswordPlugin.java:156`** encrypts the password with RSA/PKCS1.
- **sqlite-jdbc `SQLiteJDBCLoader.java:139`** computes an MD5 checksum when it loads the native library. The app includes sqlite persistence.
- **google-http-client `SecurityUtils.java:129`** creates the SHA256withRSA signature that `JsonWebSignature` uses. The Google auth and GCS storage modules use it.
- **google-auth `ServiceAccountCredentials.java:844`** signs with SHA256withRSA, and `ServiceAccountJwtAccessCredentials.java:453` does the same.

**Unreachable** (I found no caller on a path from the entry point)
- **postgresql `PasswordUtil.java:121`** is the MD5 password-encoding helper. It is a deprecated utility that the driver does not call.
- **jedis `Hashing.java:24`** uses MD5 for sharding hashes, which the app doesn't use.
- **netty `WebSocketUtil.java:37` (MD5) and `:52` (SHA-1)** belong to the WebSocket handshake. The app doesn't use it.
- **tomcat `AbstractEndpoint.java:677`** logs a SHA-1 certificate fingerprint. It runs only when TLS is configured.
- **log4j `NameUtil.java:59`** computes MD5, and I found no caller of it.
- **google-http-client `SecurityUtils.java:124`** creates SHA1withRSA for the OAuth1 `OAuthRsaSigner`, and `:134` creates SHA256withECDSA. I found no caller of either.
- **google-auth `TokenVerifier.java:399`** (RSA) and **`:415`** (EC) parse keys while verifying ID tokens. I found no caller of them.
- **grpc-util `CertificateUtils.java:85`** (RSA) and **`:88`** (EC) parse private keys for gRPC TLS. They run only when TLS is configured.
- **mysql-connector-j `ExportControlled.java:310`** (RSA private-key parsing) and **`:319`** (SHA256withRSA signing) are not called from the paths I traced.

**Not covered**
- I found no hit for the algorithms you named in the BouncyCastle jar's own code or in graalvm-python's `CertUtils`. Both pass algorithm names through as variables. I did not check whether the app reaches them.
- Other hash and key uses with a variable algorithm name, such as spring-core `DigestUtils`, httpclient digest authentication and mongodb SCRAM, are not listed. The same goes for the many MD5 uses in the aws, azure, cassandra, redisson, pdfbox and jodd dependencies. I did not trace their callers.

```json
{"claims": [
{"component": "org.springframework.boot/spring-boot@4.1.1", "file": "org/springframework/boot/system/ApplicationTemp.java", "lines": [204, 204], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "org.postgresql/postgresql@42.7.13", "file": "org/postgresql/util/MD5Digest.java", "lines": [33, 33], "algorithm": "MD5", "what": "hash", "verdict": "reachable"},
{"component": "org.postgresql/postgresql@42.7.13", "file": "org/postgresql/util/PasswordUtil.java", "lines": [121, 121], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "com.mysql/mysql-connector-j@9.7.0", "file": "com/mysql/cj/protocol/Security.java", "lines": [90, 90], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "com.mysql/mysql-connector-j@9.7.0", "file": "com/mysql/cj/protocol/ExportControlled.java", "lines": [255, 255], "algorithm": "RSA", "what": "key", "verdict": "reachable"},
{"component": "com.mysql/mysql-connector-j@9.7.0", "file": "com/mysql/cj/protocol/ExportControlled.java", "lines": [310, 310], "algorithm": "RSA", "what": "key", "verdict": "unreachable"},
{"component": "com.mysql/mysql-connector-j@9.7.0", "file": "com/mysql/cj/protocol/ExportControlled.java", "lines": [319, 319], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "com.mysql/mysql-connector-j@9.7.0", "file": "com/mysql/cj/protocol/a/authentication/CachingSha2PasswordPlugin.java", "lines": [156, 156], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "reachable"},
{"component": "org.xerial/sqlite-jdbc@3.53.2.1", "file": "org/sqlite/SQLiteJDBCLoader.java", "lines": [139, 139], "algorithm": "MD5", "what": "hash", "verdict": "reachable"},
{"component": "redis.clients/jedis@7.4.1", "file": "redis/clients/jedis/util/Hashing.java", "lines": [24, 24], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "io.netty/netty-codec-http@4.2.17.Final", "file": "io/netty/handler/codec/http/websocketx/WebSocketUtil.java", "lines": [37, 37], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "io.netty/netty-codec-http@4.2.17.Final", "file": "io/netty/handler/codec/http/websocketx/WebSocketUtil.java", "lines": [52, 52], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "org.apache.tomcat.embed/tomcat-embed-core@11.0.25", "file": "org/apache/tomcat/util/net/AbstractEndpoint.java", "lines": [677, 677], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "org.apache.logging.log4j/log4j-core@2.25.5", "file": "org/apache/logging/log4j/core/util/NameUtil.java", "lines": [59, 59], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "com.google.http-client/google-http-client@2.1.0", "file": "com/google/api/client/util/SecurityUtils.java", "lines": [124, 124], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "com.google.http-client/google-http-client@2.1.0", "file": "com/google/api/client/util/SecurityUtils.java", "lines": [129, 129], "algorithm": "RSA", "what": "signature", "verdict": "reachable"},
{"component": "com.google.http-client/google-http-client@2.1.0", "file": "com/google/api/client/util/SecurityUtils.java", "lines": [134, 134], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "com.google.auth/google-auth-library-oauth2-http@1.42.1", "file": "com/google/auth/oauth2/ServiceAccountCredentials.java", "lines": [844, 844], "algorithm": "RSA", "what": "signature", "verdict": "reachable"},
{"component": "com.google.auth/google-auth-library-oauth2-http@1.42.1", "file": "com/google/auth/oauth2/ServiceAccountJwtAccessCredentials.java", "lines": [453, 453], "algorithm": "RSA", "what": "signature", "verdict": "reachable"},
{"component": "com.google.auth/google-auth-library-oauth2-http@1.42.1", "file": "com/google/auth/oauth2/TokenVerifier.java", "lines": [399, 399], "algorithm": "RSA", "what": "key", "verdict": "unreachable"},
{"component": "com.google.auth/google-auth-library-oauth2-http@1.42.1", "file": "com/google/auth/oauth2/TokenVerifier.java", "lines": [415, 415], "algorithm": "ECDSA", "what": "key", "verdict": "unreachable"},
{"component": "io.grpc/grpc-util@1.83.1", "file": "io/grpc/util/CertificateUtils.java", "lines": [85, 85], "algorithm": "RSA", "what": "key", "verdict": "unreachable"},
{"component": "io.grpc/grpc-util@1.83.1", "file": "io/grpc/util/CertificateUtils.java", "lines": [88, 88], "algorithm": "ECDSA", "what": "key", "verdict": "unreachable"}
]}
```