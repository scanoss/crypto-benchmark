This answer is partial. I did not trace a call path from `Conductor.main` to every use. The inventory has about 180 MD5 and SHA-1 findings, plus RSA, DSA and EC findings. For most of them it gives "unknown" or "unreachable", and I could not confirm those from source. I grepped the dependency source for direct uses of the target algorithms. I confirmed each claim below by reading its line. I took the call path from the inventory's reachability label, except where I say otherwise.

**Reachable**
- **PDFBox, MD5** (`MessageDigests.java:39`): the inventory marks it reachable. The app calls `Loader.loadPDF` in `ai/.../PageText.java:68`. The encryption handlers call `getMD5()` from `StandardSecurityHandler` and `SecurityHandler`.
- **PDFBox, SHA-1** (`MessageDigests.java:55`): the inventory says "unknown". I marked it reachable because `PublicKeySecurityHandler` calls it, and I took that handler to be reachable through the same loading code. I did not trace it.
- **Spring Boot, SHA-1** (`ApplicationTemp.java:204`): it hashes the application directory. I judged it reachable because Spring Boot builds a temp directory at startup. This is my own reasoning, not an inventory label or a traced path.
- **Netty, RSA, DSA and EC key parsing** (`SslContext.java:1296`, `1299`, `1302`): it tries RSA, then DSA, then EC when it loads a private key. The inventory marks these lines reachable.

**Unreachable**
- **PostgreSQL JDBC, MD5:** `MD5Digest.java:33` and `PasswordUtil.java:121`.
- **Tomcat, MD5:** `PEMFile.java:591`.
- **Netty websocket, MD5 and SHA-1:** `WebSocketUtil.java:37` and `:52`.
- **gRPC util, RSA and EC:** `CertificateUtils.java:85` and `:88`.
- **RabbitMQ client, RSA, EC and DSA:** `PemReader.java:205`, `:212` and `:219`.
- **Apache HttpClient and HttpClient5, MD5:** `NTLMEngineImpl.java:1828` and `:1848`.
- **Cassandra driver, MD5:** `UUIDs.java:124`, `PagingState.java:88` and `Token.java:566`.
- **Google http-client, RSA and ECDSA:** `SecurityUtils.java:119`, `:124` and `:134`.
- **Log4j, MD5:** `NameUtil.java:59`.
- **Azure storage common, MD5:** `UploadUtils.java:165`.
- **Google cloud core, MD5:** `BaseEmulatorHelper.java:459`.

For all of these except Google http-client, the inventory has the "unreachable" label. For Google http-client the label is only on the SHA1withRSA line (124); I applied it to lines 119 and 134 as well.

**Not decided**
- **Inventory says "unknown":**
  - MySQL connector: `Security.java:90` (SHA-1), `ExportControlled.java:255`/`:264`/`:310`/`:319` (RSA).
  - Kafka: `AssertionUtils.java:82`/`:88`/`:90` (RSA, ECDSA).
  - Tomcat: `AbstractEndpoint.java:677` (SHA-1, a certificate fingerprint written to a log).
  - Redisson: SHA-1 in `ServiceManager.java:371`, `RedissonPriorityQueue.java:128` and `RedissonSortedSet.java:138`.
  - jnats: `WebSocket.java:133` (SHA-1).
  - Jedis: `Hashing.java:24` (MD5).
  - Spring Security: RSA in `RsaKeyHelper` and `KeyStoreKeyFactory`.
  - The inventory also lists many BouncyCastle, Conscrypt and Guava findings.
- **Inventory says "unreachable", not verified:**
  - Most BouncyCastle findings.
- **Not examined:**
  - HttpClient `DigestScheme` (MD5, inventory says "unknown").
  - The commons-codec findings (`DigestUtils` and `HmacUtils`). The inventory says "reachable" for `DigestUtils.java:170`, but that line is a generic `getDigest(algorithm)` that fixes no algorithm, so I left it out.

```json
{"claims": [
{"component": "pkg:maven/org.apache.pdfbox/pdfbox@3.0.5", "file": "org/apache/pdfbox/pdmodel/encryption/MessageDigests.java", "lines": [39, 39], "algorithm": "MD5", "what": "hash", "verdict": "reachable"},
{"component": "pkg:maven/org.apache.pdfbox/pdfbox@3.0.5", "file": "org/apache/pdfbox/pdmodel/encryption/MessageDigests.java", "lines": [55, 55], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "pkg:maven/org.springframework.boot/spring-boot@4.1.1", "file": "org/springframework/boot/system/ApplicationTemp.java", "lines": [204, 204], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "pkg:maven/io.netty/netty-handler@4.2.17.Final", "file": "io/netty/handler/ssl/SslContext.java", "lines": [1296, 1296], "algorithm": "RSA", "what": "key", "verdict": "reachable"},
{"component": "pkg:maven/io.netty/netty-handler@4.2.17.Final", "file": "io/netty/handler/ssl/SslContext.java", "lines": [1299, 1299], "algorithm": "DSA", "what": "key", "verdict": "reachable"},
{"component": "pkg:maven/io.netty/netty-handler@4.2.17.Final", "file": "io/netty/handler/ssl/SslContext.java", "lines": [1302, 1302], "algorithm": "ECDSA", "what": "key", "verdict": "reachable"},
{"component": "pkg:maven/org.postgresql/postgresql@42.7.13", "file": "org/postgresql/util/MD5Digest.java", "lines": [33, 33], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:maven/org.postgresql/postgresql@42.7.13", "file": "org/postgresql/util/PasswordUtil.java", "lines": [121, 121], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.25", "file": "org/apache/tomcat/util/net/jsse/PEMFile.java", "lines": [591, 591], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:maven/io.netty/netty-codec-http@4.2.17.Final", "file": "io/netty/handler/codec/http/websocketx/WebSocketUtil.java", "lines": [37, 37], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:maven/io.netty/netty-codec-http@4.2.17.Final", "file": "io/netty/handler/codec/http/websocketx/WebSocketUtil.java", "lines": [52, 52], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:maven/io.grpc/grpc-util@1.83.1", "file": "io/grpc/util/CertificateUtils.java", "lines": [85, 85], "algorithm": "RSA", "what": "key", "verdict": "unreachable"},
{"component": "pkg:maven/io.grpc/grpc-util@1.83.1", "file": "io/grpc/util/CertificateUtils.java", "lines": [88, 88], "algorithm": "ECDSA", "what": "key", "verdict": "unreachable"},
{"component": "pkg:maven/com.rabbitmq/amqp-client@5.38.0", "file": "com/rabbitmq/client/PemReader.java", "lines": [205, 205], "algorithm": "RSA", "what": "key", "verdict": "unreachable"},
{"component": "pkg:maven/com.rabbitmq/amqp-client@5.38.0", "file": "com/rabbitmq/client/PemReader.java", "lines": [212, 212], "algorithm": "ECDSA", "what": "key", "verdict": "unreachable"},
{"component": "pkg:maven/com.rabbitmq/amqp-client@5.38.0", "file": "com/rabbitmq/client/PemReader.java", "lines": [219, 219], "algorithm": "DSA", "what": "key", "verdict": "unreachable"},
{"component": "pkg:maven/org.apache.httpcomponents.client5/httpclient5@5.6.4", "file": "org/apache/hc/client5/http/impl/auth/NTLMEngineImpl.java", "lines": [1828, 1828], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:maven/org.apache.httpcomponents/httpclient@4.5.13", "file": "org/apache/http/impl/auth/NTLMEngineImpl.java", "lines": [1848, 1848], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:maven/com.datastax.cassandra/cassandra-driver-core@3.10.2", "file": "com/datastax/driver/core/utils/UUIDs.java", "lines": [124, 124], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:maven/com.datastax.cassandra/cassandra-driver-core@3.10.2", "file": "com/datastax/driver/core/PagingState.java", "lines": [88, 88], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:maven/com.datastax.cassandra/cassandra-driver-core@3.10.2", "file": "com/datastax/driver/core/Token.java", "lines": [566, 566], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:maven/com.google.http-client/google-http-client@1.44.1", "file": "com/google/api/client/util/SecurityUtils.java", "lines": [124, 124], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "pkg:maven/com.google.http-client/google-http-client@1.44.1", "file": "com/google/api/client/util/SecurityUtils.java", "lines": [119, 119], "algorithm": "RSA", "what": "key", "verdict": "unreachable"},
{"component": "pkg:maven/com.google.http-client/google-http-client@1.44.1", "file": "com/google/api/client/util/SecurityUtils.java", "lines": [134, 134], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "pkg:maven/org.apache.logging.log4j/log4j-core@2.25.5", "file": "org/apache/logging/log4j/core/util/NameUtil.java", "lines": [59, 59], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:maven/com.azure/azure-storage-common@12.24.1", "file": "com/azure/storage/common/implementation/UploadUtils.java", "lines": [165, 165], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:maven/com.google.cloud/google-cloud-core@2.36.1", "file": "com/google/cloud/testing/BaseEmulatorHelper.java", "lines": [459, 459], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"}
]}
```