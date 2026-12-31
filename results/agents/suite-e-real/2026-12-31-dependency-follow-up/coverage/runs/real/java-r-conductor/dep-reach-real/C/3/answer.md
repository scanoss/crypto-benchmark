I could not trace every call path through the whole dependency tree, so this list is partial. The inventory scan failed (it was OOM-killed) and returned nothing, so everything below comes from my own searches of the dependency source. I covered the JDK-style API calls (`MessageDigest.getInstance`, `Signature.getInstance`, `KeyFactory.getInstance` and similar). I did not go through the BouncyCastle jar (`bcprov-lts8on`). It is a provider library with hundreds of RSA, DSA, EC and EdDSA classes, and the app only names it as a dependency in `app/build.gradle`. I found no direct call into it from the app's main code.

Reachability is a judgement from the app's wiring, not a full call graph. Each "reachable" verdict rests on one of two things. Either the dependency is a runtime component that Spring Boot starts or invokes during normal operation (the Postgres driver, Spring Boot's temp-dir setup, the sqlite loader). Or the app uses the module that contains the call (Google auth for GCS and Gemini Vertex, and Redisson through redis-lock). Verdicts are "unreachable" where the app never uses the feature that leads to the call (sharded Jedis, PDF encryption, content-version resource handling, token verification). The Redisson SHA-1 and Google signing calls are the least certain "reachable" verdicts.

**Reachable**
- `org.postgresql/postgresql`: MD5 in `MD5Digest.java:33` and `PasswordUtil.java:121`. These run when the server asks for MD5 password authentication.
- `org.springframework.boot/spring-boot`: SHA-1 in `ApplicationTemp.java:204`. It hashes the application's location to name its temp directory.
- `org.xerial/sqlite-jdbc`: MD5 in `SQLiteJDBCLoader.java:139`. It runs when the loader extracts the native library, and the app uses sqlite persistence.
- `org.redisson/redisson` (used by redis-lock): SHA-1 in `ServiceManager.java:371`.
- `com.google.http-client/google-http-client` (used by the GCS and Gemini Vertex auth): `SecurityUtils.java:119` (RSA key factory) and `SecurityUtils.java:129` (SHA256withRSA). I treat these as reachable because google-auth signs with `SHA256withRSA` (`OAuth2Utils.SIGNATURE_ALGORITHM`).
- `com.google.auth/google-auth-library-oauth2-http`: SHA256withRSA signing in `ServiceAccountCredentials.java:844` and `ServiceAccountJwtAccessCredentials.java:453`.
- `io.grpc/grpc-util`: RSA and EC key parsing in `CertificateUtils.java:85` and `:88`. This is the TLS key-loading helper, and I did not confirm a call path to it from the app.

**Unreachable**
- `redis.clients/jedis` `Hashing.java:24`: MD5 is used only for sharded hashing, which the app never uses.
- `org.redisson/redisson` `RedissonPriorityQueue.java:128` and `RedissonSortedSet.java:138`: SHA-1. The app does not use priority queues or sorted sets.
- `org.apache.pdfbox`: MD5 in `MessageDigests.java:39` and SHA-1 in `MessageDigests.java:55`. The app only renders PDFs and does not use PDF encryption.
- `org.apache.logging.log4j/log4j-core` `NameUtil.java:59`: MD5, not called by the app.
- `org.springframework/spring-webmvc` `ContentVersionStrategy.java:45`: MD5 in the content-version resource strategy, which the app does not configure.
- `com.google.auth/google-auth-library-oauth2-http` `TokenVerifier.java:399` (RSA) and `:415` (EC): the app never uses token verification.
- `com.google.http-client/google-http-client` `SecurityUtils.java:124` (SHA1withRSA) and `:134` (SHA256withECDSA): I found no caller on the app's path.

```json
{"claims": [
{"component":"org.postgresql/postgresql@42.7.13","file":"org/postgresql/util/MD5Digest.java","lines":[33,33],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"org.postgresql/postgresql@42.7.13","file":"org/postgresql/util/PasswordUtil.java","lines":[121,121],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"org.springframework.boot/spring-boot@4.1.1","file":"org/springframework/boot/system/ApplicationTemp.java","lines":[204,204],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"org.xerial/sqlite-jdbc@3.53.2.1","file":"org/sqlite/SQLiteJDBCLoader.java","lines":[139,139],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"org.redisson/redisson@3.22.0","file":"org/redisson/connection/ServiceManager.java","lines":[371,371],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"com.google.http-client/google-http-client@2.1.0","file":"com/google/api/client/util/SecurityUtils.java","lines":[119,119],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"com.google.http-client/google-http-client@2.1.0","file":"com/google/api/client/util/SecurityUtils.java","lines":[129,129],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"com.google.auth/google-auth-library-oauth2-http@1.42.1","file":"com/google/auth/oauth2/ServiceAccountCredentials.java","lines":[844,844],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"com.google.auth/google-auth-library-oauth2-http@1.42.1","file":"com/google/auth/oauth2/ServiceAccountJwtAccessCredentials.java","lines":[453,453],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"io.grpc/grpc-util@1.83.1","file":"io/grpc/util/CertificateUtils.java","lines":[85,85],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"io.grpc/grpc-util@1.83.1","file":"io/grpc/util/CertificateUtils.java","lines":[88,88],"algorithm":"ECDSA","what":"key","verdict":"reachable"},
{"component":"redis.clients/jedis@7.4.1","file":"redis/clients/jedis/util/Hashing.java","lines":[24,24],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.redisson/redisson@3.22.0","file":"org/redisson/RedissonPriorityQueue.java","lines":[128,128],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"org.redisson/redisson@3.22.0","file":"org/redisson/RedissonSortedSet.java","lines":[138,138],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"org.apache.pdfbox/pdfbox@3.0.5","file":"org/apache/pdfbox/pdmodel/encryption/MessageDigests.java","lines":[39,39],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.apache.pdfbox/pdfbox@3.0.5","file":"org/apache/pdfbox/pdmodel/encryption/MessageDigests.java","lines":[55,55],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"org.apache.logging.log4j/log4j-core@2.25.5","file":"org/apache/logging/log4j/core/util/NameUtil.java","lines":[59,59],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.springframework/spring-webmvc@7.0.9","file":"org/springframework/web/servlet/resource/ContentVersionStrategy.java","lines":[45,45],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"com.google.auth/google-auth-library-oauth2-http@1.42.1","file":"com/google/auth/oauth2/TokenVerifier.java","lines":[399,399],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"com.google.auth/google-auth-library-oauth2-http@1.42.1","file":"com/google/auth/oauth2/TokenVerifier.java","lines":[415,415],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"com.google.http-client/google-http-client@2.1.0","file":"com/google/api/client/util/SecurityUtils.java","lines":[124,124],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"com.google.http-client/google-http-client@2.1.0","file":"com/google/api/client/util/SecurityUtils.java","lines":[134,134],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"}
]}
```