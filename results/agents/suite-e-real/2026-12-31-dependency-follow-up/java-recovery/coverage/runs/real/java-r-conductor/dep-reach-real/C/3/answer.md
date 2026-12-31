I could only partly answer this. Budget and time limits stopped me from tracing every use. The inventory's reachability flags are also unreliable. For example, it marks Postgres MD5 as unreachable although the call chain exists. So I judged each use from the source. Where I didn't read the full call chain, the entry says so.

I did not list uses inside BouncyCastle (`bcprov-lts8on`) or Conscrypt. They hold the bulk of the inventory's findings. I did not list any `HMAC-SHA1`/`HMAC-MD5` or `PBKDF2WithHmacSHA1` uses, because the question names only the hash algorithms themselves. I also did not trace Kafka's RSA/ECDSA assertion signing, RabbitMQ's `PemReader`, Cassandra's MD5, Mongo, NATS, Tomcat's digest code, or Netty's SHA-1 fingerprint trust manager.

**Reachable**
- **`pdfbox` MD5 and SHA-1** (`MessageDigests.java` lines 39 and 55). `PageText` calls `Loader.loadPDF`, which decrypts encrypted PDFs. The MD5 call is used by the standard security handler. The SHA-1 call is used by the public-key handler. I did not trace the PDFBox side of this chain end to end.
- **`redisson` SHA-1** (`ServiceManager.java` line 371). `RedisLock` uses redisson locks, and the lock scripts go through `CommandAsyncService` to `calcSHA`.
- **`postgresql` MD5** (`MD5Digest.java` line 33 and `PasswordUtil.java` line 121). `ConnectionFactoryImpl` calls `MD5Digest.encode` during MD5 password authentication. The app has Postgres persistence and storage modules.
- **`mysql-connector-j` SHA-1 and RSA** (`Security.java` line 90 and `ExportControlled.java` line 255). `scramble411` is the native-password SHA-1 scramble. Line 255 parses the RSA public key used for password exchange. The app has a MySQL persistence module.
- **`netty-handler` RSA, DSA and EC key parsing** (`SslContext.java` lines 1296, 1299 and 1302). These are `KeyFactory` calls on the TLS private-key path. The inventory also marks them reachable.
- **`google-auth-library-oauth2-http` RSA signing** (`ServiceAccountCredentials.java` line 844). The signature algorithm is `SHA256withRSA`. `GcsFileStorageConfiguration` builds `GoogleCredentials`, so this is reachable when the GCS module is used.

**Unreachable**
I found no caller from the entry point, or the inventory flags them unreachable.
- **`netty-codec-http` `WebSocketUtil`** MD5 (line 37) and SHA-1 (line 52).
- **`httpclient` NTLM** MD5 (`NTLMEngineImpl.java` line 1848 in 4.5.14, line 1828 in 5.6.4 under `httpclient5`).
- **`log4j-core` `NameUtil`** MD5 (line 59).
- **`sqlite-jdbc` `SQLiteJDBCLoader.md5sum`** MD5 (line 139). The loader never calls it.
- **`jedis` `Hashing.MD5`** (line 24). Nothing uses it.
- **`redisson`** SHA-1 in `RedissonPriorityQueue.java` (line 128) and `RedissonSortedSet.java` (line 138). The app doesn't use those classes.
- **`google-http-client` `SecurityUtils`** `SHA1withRSA` (line 124). The inventory flags it unreachable.
- **`spring-security-crypto` `RsaKeyHelper`** RSA (lines 93, 156 and 249). The app doesn't use it.
- **`spring-security-crypto` `KeyStoreKeyFactory`** RSA (line 89). The app doesn't use it.
- **`spring-security-core` `RsaKeyConverters`** RSA (line 154). The app doesn't use it.

```json
{"claims": [
{"component": "pkg:maven/org.apache.pdfbox/pdfbox@3.0.5", "file": "org/apache/pdfbox/pdmodel/encryption/MessageDigests.java", "lines": [39, 39], "algorithm": "MD5", "what": "hash", "verdict": "reachable"},
{"component": "pkg:maven/org.apache.pdfbox/pdfbox@3.0.5", "file": "org/apache/pdfbox/pdmodel/encryption/MessageDigests.java", "lines": [55, 55], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "pkg:maven/org.redisson/redisson@3.22.0", "file": "org/redisson/connection/ServiceManager.java", "lines": [371, 371], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "pkg:maven/org.postgresql/postgresql@42.7.13", "file": "org/postgresql/util/MD5Digest.java", "lines": [33, 33], "algorithm": "MD5", "what": "hash", "verdict": "reachable"},
{"component": "pkg:maven/org.postgresql/postgresql@42.7.13", "file": "org/postgresql/util/PasswordUtil.java", "lines": [121, 121], "algorithm": "MD5", "what": "hash", "verdict": "reachable"},
{"component": "pkg:maven/com.mysql/mysql-connector-j@9.7.0", "file": "com/mysql/cj/protocol/Security.java", "lines": [90, 90], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "pkg:maven/com.mysql/mysql-connector-j@9.7.0", "file": "com/mysql/cj/protocol/ExportControlled.java", "lines": [255, 255], "algorithm": "RSA", "what": "key", "verdict": "reachable"},
{"component": "pkg:maven/io.netty/netty-handler@4.2.17.Final", "file": "io/netty/handler/ssl/SslContext.java", "lines": [1296, 1296], "algorithm": "RSA", "what": "key", "verdict": "reachable"},
{"component": "pkg:maven/io.netty/netty-handler@4.2.17.Final", "file": "io/netty/handler/ssl/SslContext.java", "lines": [1299, 1299], "algorithm": "DSA", "what": "key", "verdict": "reachable"},
{"component": "pkg:maven/io.netty/netty-handler@4.2.17.Final", "file": "io/netty/handler/ssl/SslContext.java", "lines": [1302, 1302], "algorithm": "ECDSA", "what": "key", "verdict": "reachable"},
{"component": "pkg:maven/com.google.auth/google-auth-library-oauth2-http@1.42.1", "file": "com/google/auth/oauth2/ServiceAccountCredentials.java", "lines": [844, 844], "algorithm": "RSA", "what": "signature", "verdict": "reachable"},
{"component": "pkg:maven/io.netty/netty-codec-http@4.2.17.Final", "file": "io/netty/handler/codec/http/websocketx/WebSocketUtil.java", "lines": [37, 37], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:maven/io.netty/netty-codec-http@4.2.17.Final", "file": "io/netty/handler/codec/http/websocketx/WebSocketUtil.java", "lines": [52, 52], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:maven/org.apache.httpcomponents/httpclient@4.5.14", "file": "org/apache/http/impl/auth/NTLMEngineImpl.java", "lines": [1848, 1848], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:maven/org.apache.httpcomponents.client5/httpclient5@5.6.4", "file": "org/apache/hc/client5/http/impl/auth/NTLMEngineImpl.java", "lines": [1828, 1828], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:maven/org.apache.logging.log4j/log4j-core@2.25.5", "file": "org/apache/logging/log4j/core/util/NameUtil.java", "lines": [59, 59], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:maven/org.xerial/sqlite-jdbc@3.53.2.1", "file": "org/sqlite/SQLiteJDBCLoader.java", "lines": [139, 139], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:maven/redis.clients/jedis@7.4.1", "file": "redis/clients/jedis/util/Hashing.java", "lines": [24, 24], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:maven/org.redisson/redisson@3.22.0", "file": "org/redisson/RedissonPriorityQueue.java", "lines": [128, 128], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:maven/org.redisson/redisson@3.22.0", "file": "org/redisson/RedissonSortedSet.java", "lines": [138, 138], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:maven/com.google.http-client/google-http-client@2.1.0", "file": "com/google/api/client/util/SecurityUtils.java", "lines": [124, 124], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "pkg:maven/org.springframework.security/spring-security-crypto@7.1.1", "file": "org/springframework/security/crypto/encrypt/RsaKeyHelper.java", "lines": [93, 93], "algorithm": "RSA", "what": "key", "verdict": "unreachable"},
{"component": "pkg:maven/org.springframework.security/spring-security-crypto@7.1.1", "file": "org/springframework/security/crypto/encrypt/RsaKeyHelper.java", "lines": [156, 156], "algorithm": "RSA", "what": "key-generation", "verdict": "unreachable"},
{"component": "pkg:maven/org.springframework.security/spring-security-crypto@7.1.1", "file": "org/springframework/security/crypto/encrypt/RsaKeyHelper.java", "lines": [249, 249], "algorithm": "RSA", "what": "key", "verdict": "unreachable"},
{"component": "pkg:maven/org.springframework.security/spring-security-crypto@7.1.1", "file": "org/springframework/security/crypto/encrypt/KeyStoreKeyFactory.java", "lines": [89, 89], "algorithm": "RSA", "what": "key", "verdict": "unreachable"},
{"component": "pkg:maven/org.springframework.security/spring-security-core@7.1.1", "file": "org/springframework/security/converter/RsaKeyConverters.java", "lines": [154, 154], "algorithm": "RSA", "what": "key", "verdict": "unreachable"}
]}
```