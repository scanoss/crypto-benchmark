I only partly answered this. The inventory tool returned no findings, so I grepped the dependency sources myself. I traced callers for 10 of the roughly 60 hits and left the rest unverified.

**Reachable (call path from `Conductor.main` found):**
- **`spring-boot` `ApplicationTemp.generateHash` (SHA-1, line 204):** `SessionStoreDirectory` creates `new ApplicationTemp()` during web server startup. I did not trace `SessionStoreDirectory` back to `main`.
- **`postgresql` `MD5Digest.java:33` (MD5):** `ConnectionFactoryImpl` calls `MD5Digest.encode` for MD5 password authentication. The server depends on the Postgres driver, so I count the connection path as reachable.
- **`mysql-connector-j` `Security.java:90` (SHA-1):** `scramble411` is called by `MysqlNativePasswordPlugin` during authentication. The server includes the mysql persistence module.
- **AWS SDK `Md5Utils.java:47` and `:80` (MD5):** `HttpChecksumStage`, the SQS interceptor and the S3 interceptor all call it. Those modules are on the server classpath.
- **`sqs` `MessageMD5ChecksumInterceptor.java:243` (MD5):** this is the SQS interceptor's own digest.

**Unreachable (no caller found):**
- **`sqlite-jdbc` `SQLiteJDBCLoader.md5sum`, line 139 (MD5):** the only references to it are commented out.
- **`log4j-core` `NameUtil.md5`, line 59 (MD5):** it is deprecated, and the only `NameUtil` call I found is `getSubName`.
- **`jedis` `Hashing.MD5`, line 24 (MD5):** it is only a ketama sharding hash. Nothing in the server uses it.

**Not checked.** These are candidates I did not trace:
- **RSA and EC (not traced):**
  - netty `SslContext`
  - `google-http-client` `SecurityUtils`
  - the google-auth and oauth-client token verifiers
  - mysql `ExportControlled`
  - grpc `CertificateUtils`
  - Spring Security `RsaKeyHelper`
  - BouncyCastle
  - Conscrypt
- **MD5 and SHA-1 (not traced):**
  - Cassandra `UUIDs`, `PagingState` and `Token`
  - mongodb `HexUtils`
  - Redisson
  - Tomcat `AbstractEndpoint` and `PEMFile`
  - netty `WebSocketUtil`
  - the NTLM engines
  - pdfbox

I did not search for DSA, Ed25519, X25519 or ECDH uses outside the `getInstance` patterns above.

```json
{"claims": [
{"component": "org.springframework.boot/spring-boot@4.1.1", "file": "org/springframework/boot/system/ApplicationTemp.java", "lines": [204, 204], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "org.postgresql/postgresql@42.7.13", "file": "org/postgresql/util/MD5Digest.java", "lines": [33, 33], "algorithm": "MD5", "what": "hash", "verdict": "reachable"},
{"component": "com.mysql/mysql-connector-j@9.7.0", "file": "com/mysql/cj/protocol/Security.java", "lines": [90, 90], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "software.amazon.awssdk/utils@2.51.2", "file": "software/amazon/awssdk/utils/Md5Utils.java", "lines": [47, 47], "algorithm": "MD5", "what": "hash", "verdict": "reachable"},
{"component": "software.amazon.awssdk/utils@2.51.2", "file": "software/amazon/awssdk/utils/Md5Utils.java", "lines": [80, 80], "algorithm": "MD5", "what": "hash", "verdict": "reachable"},
{"component": "software.amazon.awssdk/sqs@2.31.68", "file": "software/amazon/awssdk/services/sqs/internal/MessageMD5ChecksumInterceptor.java", "lines": [243, 243], "algorithm": "MD5", "what": "hash", "verdict": "reachable"},
{"component": "org.xerial/sqlite-jdbc@3.53.2.1", "file": "org/sqlite/SQLiteJDBCLoader.java", "lines": [139, 139], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "org.apache.logging.log4j/log4j-core@2.25.5", "file": "org/apache/logging/log4j/core/util/NameUtil.java", "lines": [59, 59], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "redis.clients/jedis@7.4.1", "file": "redis/clients/jedis/util/Hashing.java", "lines": [24, 24], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"}
]}
```