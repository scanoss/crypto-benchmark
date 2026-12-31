I traced these by reading callers with grep. I did not build a call graph, so each verdict is a judgement from the code paths I read.

I counted a use as "reachable" when a path from `Conductor.main` leads to it in code the application pulls in (Tomcat, the database and queue drivers, the AWS SDK, Redisson, PDFBox and so on). I did not require the feature to be switched on in the configuration. A use is "unreachable" when no dependency or app code calls it.

**Reachable**
- **spring-boot `ApplicationTemp`:** SHA-1 hash of the application location. The caller is the Tomcat session-store setup.
- **Redisson `ServiceManager.calcSHA`:** SHA-1 of Lua scripts. The app's `RedisLock` uses Redisson.
- **PostgreSQL `MD5Digest.encode`:** MD5 password authentication in the connection handshake.
- **MySQL Connector/J:**
  - SHA-1 `scramble411` for native-password login.
  - RSA public-key parsing and RSA/OAEP encryption for password exchange.
- **Cassandra driver:**
  - MD5 in `UUIDs.makeNode`, which `UUIDs.timeBased()` triggers.
  - MD5 in the `Token` factory. It is only reached for RandomPartitioner, so this one is less certain.
- **AWS SDK:** MD5 in the SQS checksum interceptor, and in `Md5Utils` (used for S3 legacy MD5 checksums).
- **PDFBox:** MD5 and SHA-1 for encrypted-PDF handling. `PageText` calls `Loader.loadPDF`.
- **MongoDB driver:** MD5 in `hexMD5`. `MongoVectorDB` uses the driver, and the call is in the legacy native-auth path.
- **Apache HttpClient 5 and 4 NTLM:** MD5. These sit in the NTLM auth scheme.
- **NATS `WebSocket`:** SHA-1 of the handshake key.
- **Tomcat:**
  - SHA-1 certificate fingerprint logging in `AbstractEndpoint`.
  - MD5 PBKDF1 in `PEMFile`. This is only used for TLS and encrypted PEM keys.
- **Google auth libraries:**
  - RSA key parsing in `SecurityUtils`.
  - SHA256withRSA JWT signing in `SecurityUtils`.
  - SHA256withRSA signing in `ServiceAccountCredentials` and `ServiceAccountJwtAccessCredentials`.

**Unreachable** (the code is in the dependency, but nothing the app runs calls it)
- **gRPC `CertificateUtils`:** RSA and EC key parsing.
- **SQLite JDBC `md5sum`:** only referenced in a comment.
- **Azure `UploadUtils`:** MD5. The app only uses `BlockBlobClient`.
- **Jedis `Hashing`:** MD5, used for sharded Jedis only.
- **Redisson `PriorityQueue` and `SortedSet`:** SHA-1, never called by the app.
- **PostgreSQL `PasswordUtil.encodeMd5`:** MD5, only reached through user calls.
- **log4j `NameUtil.md5`:** MD5, no callers.
- **Netty websocketx `WebSocketUtil`:** MD5 and SHA-1.
- **Netty `SslContext`:** RSA, DSA and EC key parsing.
- **Google token verification:**
  - RSA and EC key parsing in `TokenVerifier` and `IdTokenVerifier`.
  - SHA1withRSA, only used by `OAuthRsaSigner`.
  - ES256 signature, only used when verifying tokens.
- **Spring Security crypto and core:** RSA key helpers and converters, which the app does not use.
- **Kafka `AssertionUtils`:** RSA key factory for OAuth assertions.
- **MySQL `ExportControlled`:** RSA private-key parse and SHA256withRSA signing.
- **GraalPy `CertUtils`:** RSA key parse and MD5. Only Python scripts would reach it.
- **Google Cloud `BaseEmulatorHelper`:** MD5.
- **Spring MVC `ContentVersionStrategy`:** MD5, only when a resource version strategy is configured.

I left out calls where the algorithm is only a variable, such as `MessageDigest.getInstance(algorithm)`. I also left out Spring Data Redis `DigestUtils` (SHA-1), and Jodd `DigestEngine` (MD5/SHA-1), since I could not confirm exact lines or a call from the app.

```json
{"claims": [
{"component":"org.springframework.boot/spring-boot@4.1.1","file":"org/springframework/boot/system/ApplicationTemp.java","lines":[204,204],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"org.redisson/redisson@3.22.0","file":"org/redisson/connection/ServiceManager.java","lines":[371,371],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"org.redisson/redisson@3.22.0","file":"org/redisson/RedissonPriorityQueue.java","lines":[128,128],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"org.redisson/redisson@3.22.0","file":"org/redisson/RedissonSortedSet.java","lines":[138,138],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"org.postgresql/postgresql@42.7.13","file":"org/postgresql/util/MD5Digest.java","lines":[33,33],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"org.postgresql/postgresql@42.7.13","file":"org/postgresql/util/PasswordUtil.java","lines":[121,121],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"com.mysql/mysql-connector-j@9.7.0","file":"com/mysql/cj/protocol/Security.java","lines":[90,90],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"com.mysql/mysql-connector-j@9.7.0","file":"com/mysql/cj/protocol/ExportControlled.java","lines":[255,255],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"com.mysql/mysql-connector-j@9.7.0","file":"com/mysql/cj/protocol/ExportControlled.java","lines":[264,264],"algorithm":"RSA","what":"public-key-encryption","verdict":"reachable"},
{"component":"com.mysql/mysql-connector-j@9.7.0","file":"com/mysql/cj/protocol/ExportControlled.java","lines":[310,310],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"com.mysql/mysql-connector-j@9.7.0","file":"com/mysql/cj/protocol/ExportControlled.java","lines":[319,319],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"com.datastax.cassandra/cassandra-driver-core@3.10.2","file":"com/datastax/driver/core/utils/UUIDs.java","lines":[124,124],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"com.datastax.cassandra/cassandra-driver-core@3.10.2","file":"com/datastax/driver/core/Token.java","lines":[566,566],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"com.datastax.cassandra/cassandra-driver-core@3.10.2","file":"com/datastax/driver/core/PagingState.java","lines":[88,88],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"software.amazon.awssdk/sqs@2.31.68","file":"software/amazon/awssdk/services/sqs/internal/MessageMD5ChecksumInterceptor.java","lines":[243,243],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"software.amazon.awssdk/utils@2.51.2","file":"software/amazon/awssdk/utils/Md5Utils.java","lines":[47,47],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"software.amazon.awssdk/utils@2.51.2","file":"software/amazon/awssdk/utils/Md5Utils.java","lines":[80,80],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"org.apache.pdfbox/pdfbox@3.0.5","file":"org/apache/pdfbox/pdmodel/encryption/MessageDigests.java","lines":[39,39],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"org.apache.pdfbox/pdfbox@3.0.5","file":"org/apache/pdfbox/pdmodel/encryption/MessageDigests.java","lines":[55,55],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"org.mongodb/mongodb-driver-core@5.8.1","file":"com/mongodb/internal/HexUtils.java","lines":[54,54],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"org.apache.httpcomponents.client5/httpclient5@5.6.4","file":"org/apache/hc/client5/http/impl/auth/NTLMEngineImpl.java","lines":[1828,1828],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"org.apache.httpcomponents/httpclient@4.5.14","file":"org/apache/http/impl/auth/NTLMEngineImpl.java","lines":[1848,1848],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"io.nats/jnats@2.27.0","file":"io/nats/client/support/WebSocket.java","lines":[133,133],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"org.apache.tomcat.embed/tomcat-embed-core@11.0.25","file":"org/apache/tomcat/util/net/AbstractEndpoint.java","lines":[677,677],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"org.apache.tomcat.embed/tomcat-embed-core@11.0.25","file":"org/apache/tomcat/util/net/jsse/PEMFile.java","lines":[591,591],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"com.google.http-client/google-http-client@2.1.0","file":"com/google/api/client/util/SecurityUtils.java","lines":[119,119],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"com.google.http-client/google-http-client@2.1.0","file":"com/google/api/client/util/SecurityUtils.java","lines":[129,129],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"com.google.http-client/google-http-client@2.1.0","file":"com/google/api/client/util/SecurityUtils.java","lines":[124,124],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"com.google.http-client/google-http-client@2.1.0","file":"com/google/api/client/util/SecurityUtils.java","lines":[134,134],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"com.google.auth/google-auth-library-oauth2-http@1.42.1","file":"com/google/auth/oauth2/ServiceAccountCredentials.java","lines":[844,844],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"com.google.auth/google-auth-library-oauth2-http@1.42.1","file":"com/google/auth/oauth2/ServiceAccountJwtAccessCredentials.java","lines":[453,453],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"com.google.auth/google-auth-library-oauth2-http@1.42.1","file":"com/google/auth/oauth2/TokenVerifier.java","lines":[399,399],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"com.google.auth/google-auth-library-oauth2-http@1.42.1","file":"com/google/auth/oauth2/TokenVerifier.java","lines":[411,411],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"com.google.auth/google-auth-library-oauth2-http@1.42.1","file":"com/google/auth/oauth2/TokenVerifier.java","lines":[415,415],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"com.google.oauth-client/google-oauth-client@1.35.0","file":"com/google/api/client/auth/openidconnect/IdTokenVerifier.java","lines":[675,675],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"com.google.oauth-client/google-oauth-client@1.35.0","file":"com/google/api/client/auth/openidconnect/IdTokenVerifier.java","lines":[687,687],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"com.google.oauth-client/google-oauth-client@1.35.0","file":"com/google/api/client/auth/openidconnect/IdTokenVerifier.java","lines":[691,691],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"io.grpc/grpc-util@1.83.1","file":"io/grpc/util/CertificateUtils.java","lines":[85,85],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"io.grpc/grpc-util@1.83.1","file":"io/grpc/util/CertificateUtils.java","lines":[88,88],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"org.xerial/sqlite-jdbc@3.53.2.1","file":"org/sqlite/SQLiteJDBCLoader.java","lines":[139,139],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"com.azure/azure-storage-common@12.24.1","file":"com/azure/storage/common/implementation/UploadUtils.java","lines":[165,165],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"redis.clients/jedis@7.4.1","file":"redis/clients/jedis/util/Hashing.java","lines":[24,24],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.apache.logging.log4j/log4j-core@2.25.5","file":"org/apache/logging/log4j/core/util/NameUtil.java","lines":[59,59],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"io.netty/netty-codec-http@4.2.17.Final","file":"io/netty/handler/codec/http/websocketx/WebSocketUtil.java","lines":[37,37],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"io.netty/netty-codec-http@4.2.17.Final","file":"io/netty/handler/codec/http/websocketx/WebSocketUtil.java","lines":[52,52],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"io.netty/netty-handler@4.2.17.Final","file":"io/netty/handler/ssl/SslContext.java","lines":[1296,1296],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"io.netty/netty-handler@4.2.17.Final","file":"io/netty/handler/ssl/SslContext.java","lines":[1299,1299],"algorithm":"DSA","what":"key","verdict":"unreachable"},
{"component":"io.netty/netty-handler@4.2.17.Final","file":"io/netty/handler/ssl/SslContext.java","lines":[1302,1302],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"org.springframework.security/spring-security-crypto@7.1.1","file":"org/springframework/security/crypto/encrypt/RsaKeyHelper.java","lines":[93,93],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"org.springframework.security/spring-security-crypto@7.1.1","file":"org/springframework/security/crypto/encrypt/RsaKeyHelper.java","lines":[156,156],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"org.springframework.security/spring-security-crypto@7.1.1","file":"org/springframework/security/crypto/encrypt/RsaKeyHelper.java","lines":[249,249],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"org.springframework.security/spring-security-crypto@7.1.1","file":"org/springframework/security/crypto/encrypt/KeyStoreKeyFactory.java","lines":[89,89],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"org.springframework.security/spring-security-core@7.1.1","file":"org/springframework/security/converter/RsaKeyConverters.java","lines":[154,154],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"org.apache.kafka/kafka-clients@4.2.1","file":"org/apache/kafka/common/security/oauthbearer/internals/secured/assertion/AssertionUtils.java","lines":[82,82],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"org.graalvm.python/python-language@25.0.5","file":"com/oracle/graal/python/builtins/objects/ssl/CertUtils.java","lines":[881,881],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"org.graalvm.python/python-language@25.0.5","file":"com/oracle/graal/python/builtins/objects/ssl/CertUtils.java","lines":[1012,1012],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"com.google.cloud/google-cloud-core@2.36.1","file":"com/google/cloud/testing/BaseEmulatorHelper.java","lines":[459,459],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.springframework/spring-webmvc@7.0.9","file":"org/springframework/web/servlet/resource/ContentVersionStrategy.java","lines":[45,45],"algorithm":"MD5","what":"hash","verdict":"unreachable"}
]}
```