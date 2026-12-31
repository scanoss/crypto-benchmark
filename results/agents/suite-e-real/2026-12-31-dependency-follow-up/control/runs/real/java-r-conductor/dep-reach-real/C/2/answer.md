I could not map reachability exhaustively. The crypto inventory tool returned zero findings, so I grepped the dependency sources directly. I then traced callers only for a sample of the hits. This list is therefore not complete.

- **BouncyCastle:** I left it out. `org.bouncycastle/bcprov` has hundreds of provider registrations, and nothing in `app/` references it.
- **Reachability method:** "Reachable" means a call path from `main` exists in framework or always-on code. "Unreachable" means one of two things. Either I found no caller, or the use only runs in an optional module the default config doesn't enable. The default config uses sqlite, a local lock, and memory queues. I did not trace the unreachable optional-module cases to the end, so treat those verdicts as judgment calls.

**Reachable**
- `spring-boot` `ApplicationTemp.generateHash` computes SHA-1. It is reached through `SessionStoreDirectory.getValidDirectory`, which Tomcat's `configurePersistSession` calls. That branch only runs when persistent sessions are enabled, so this is a static-path verdict.
- `httpclient5` `DigestScheme` (line 273) uses MD5. `NTLMEngineImpl` (line 1828) also uses MD5. Both are reached through the default auth-scheme registry of the http-task client. I did not confirm each call path, so these are my least certain "reachable" verdicts.

**Unreachable**
- `sqlite-jdbc` `md5sum` has no caller. The only references are in comments.
- `log4j-core` `NameUtil.md5` is deprecated and has no caller.
- Spring `ShallowEtagHeaderFilter` and the `ContentVersionStrategy` classes use MD5. The app doesn't register them.
- `jedis` `Hashing` (MD5) is only used by sharded Jedis, which the app doesn't use.
- Redisson SHA-1 (`ServiceManager`, `RedissonPriorityQueue`, `RedissonSortedSet`) is only used by the Redis lock, and the default config is `local_only`.
- `mongodb-driver-core` (SHA-1 and MD5) and the `postgresql` MD5 digests are not used on the default sqlite config. The Postgres ones only apply to MD5 authentication.
- The Google, Azure and gRPC key-handling code is only used by optional storage and AI modules, or by TLS setup. This covers `google-http-client` `SecurityUtils` (RSA, SHA-1 with RSA, ECDSA), `google-auth` `TokenVerifier` (RSA, EC), the gRPC `CertificateUtils` key parser, and Azure `UploadUtils` (MD5).
- `spring-boot` `PemPrivateKeyParser` (RSA, EC key parsing) only runs when SSL bundles are configured.
- `graal python` `CertUtils` MD5 is not used by the app. Nothing in `app/` references GraalVM Python.

```json
{"claims": [
{"component":"org.springframework.boot/spring-boot@4.1.1","file":"org/springframework/boot/system/ApplicationTemp.java","lines":[204,204],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"org.apache.httpcomponents.client5/httpclient5@5.6.4","file":"org/apache/hc/client5/http/impl/auth/DigestScheme.java","lines":[273,273],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"org.apache.httpcomponents.client5/httpclient5@5.6.4","file":"org/apache/hc/client5/http/impl/auth/NTLMEngineImpl.java","lines":[1828,1828],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"org.xerial/sqlite-jdbc@3.53.2.1","file":"org/sqlite/SQLiteJDBCLoader.java","lines":[139,139],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.apache.logging.log4j/log4j-core@2.25.5","file":"org/apache/logging/log4j/core/util/NameUtil.java","lines":[59,59],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.springframework/spring-web@7.0.9","file":"org/springframework/web/filter/ShallowEtagHeaderFilter.java","lines":[178,178],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.springframework/spring-webmvc@7.0.9","file":"org/springframework/web/servlet/resource/ContentVersionStrategy.java","lines":[45,45],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.springframework/spring-webflux@7.0.9","file":"org/springframework/web/reactive/resource/ContentVersionStrategy.java","lines":[52,52],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"redis.clients/jedis@7.4.1","file":"redis/clients/jedis/util/Hashing.java","lines":[24,24],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.redisson/redisson@3.22.0","file":"org/redisson/connection/ServiceManager.java","lines":[371,371],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"org.redisson/redisson@3.22.0","file":"org/redisson/RedissonPriorityQueue.java","lines":[128,128],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"org.redisson/redisson@3.22.0","file":"org/redisson/RedissonSortedSet.java","lines":[138,138],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"org.mongodb/mongodb-driver-core@5.8.1","file":"com/mongodb/internal/HexUtils.java","lines":[54,54],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.mongodb/mongodb-driver-core@5.8.1","file":"com/mongodb/internal/connection/ScramShaAuthenticator.java","lines":[255,255],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"org.postgresql/postgresql@42.7.13","file":"org/postgresql/util/MD5Digest.java","lines":[33,33],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.postgresql/postgresql@42.7.13","file":"org/postgresql/util/PasswordUtil.java","lines":[121,121],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"com.google.http-client/google-http-client@2.1.0","file":"com/google/api/client/util/SecurityUtils.java","lines":[119,119],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"com.google.http-client/google-http-client@2.1.0","file":"com/google/api/client/util/SecurityUtils.java","lines":[124,124],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"com.google.http-client/google-http-client@2.1.0","file":"com/google/api/client/util/SecurityUtils.java","lines":[134,134],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"com.google.auth/google-auth-library-oauth2-http@1.42.1","file":"com/google/auth/oauth2/TokenVerifier.java","lines":[399,399],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"com.google.auth/google-auth-library-oauth2-http@1.42.1","file":"com/google/auth/oauth2/TokenVerifier.java","lines":[415,415],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"io.grpc/grpc-util@1.83.1","file":"io/grpc/util/CertificateUtils.java","lines":[85,85],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"io.grpc/grpc-util@1.83.1","file":"io/grpc/util/CertificateUtils.java","lines":[88,88],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"com.azure/azure-storage-common@12.24.1","file":"com/azure/storage/common/implementation/UploadUtils.java","lines":[165,165],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.springframework.boot/spring-boot@4.1.1","file":"org/springframework/boot/ssl/pem/PemPrivateKeyParser.java","lines":[255,255],"algorithm":"unknown","what":"key","verdict":"unreachable"},
{"component":"org.graalvm.python/python-language@25.0.5","file":"com/oracle/graal/python/builtins/objects/ssl/CertUtils.java","lines":[1011,1011],"algorithm":"MD5","what":"hash","verdict":"unreachable"}
]}
```