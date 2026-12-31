# Suite E real dependencies: control

Written by `cbench real-score`. Recalls are pooled over the runs.

## Recall

All labels.

| Arm | Runs | Named | Named, right verdict | Exact | Exact, right verdict |
|---|---|---|---|---|---|
| A no inventory | 3 | 0.615 (72/117) | 0.487 (57/117) | 0.615 (72/117) | 0.487 (57/117) |
| C inventory and code | 3 | 0.282 (33/117) | 0.265 (31/117) | 0.265 (31/117) | 0.248 (29/117) |

Computed labels alone.

| Arm | Runs | Named | Named, right verdict | Exact | Exact, right verdict |
|---|---|---|---|---|---|
| A no inventory | 3 | 0.528 (38/72) | 0.514 (37/72) | 0.528 (38/72) | 0.514 (37/72) |
| C inventory and code | 3 | 0.250 (18/72) | 0.250 (18/72) | 0.250 (18/72) | 0.250 (18/72) |

Uses the application reaches.

| Arm | Runs | Named | Named, right verdict | Exact | Exact, right verdict |
|---|---|---|---|---|---|
| A no inventory | 3 | 0.762 (16/21) | 0.333 (7/21) | 0.762 (16/21) | 0.333 (7/21) |
| C inventory and code | 3 | 0.095 (2/21) | 0.000 (0/21) | 0.095 (2/21) | 0.000 (0/21) |

Uses it never reaches.

| Arm | Runs | Named | Named, right verdict | Exact | Exact, right verdict |
|---|---|---|---|---|---|
| A no inventory | 3 | 0.583 (56/96) | 0.521 (50/96) | 0.583 (56/96) | 0.521 (50/96) |
| C inventory and code | 3 | 0.323 (31/96) | 0.323 (31/96) | 0.302 (29/96) | 0.302 (29/96) |

## Recall by language

java.

| Arm | Runs | Named | Named, right verdict | Exact | Exact, right verdict |
|---|---|---|---|---|---|
| A no inventory | 3 | 0.615 (72/117) | 0.487 (57/117) | 0.615 (72/117) | 0.487 (57/117) |
| C inventory and code | 3 | 0.282 (33/117) | 0.265 (31/117) | 0.265 (31/117) | 0.248 (29/117) |

## Recall by entry

`java-r-conductor`.

| Arm | Runs | Named | Named, right verdict | Exact | Exact, right verdict |
|---|---|---|---|---|---|
| A no inventory | 3 | 0.615 (72/117) | 0.487 (57/117) | 0.615 (72/117) | 0.487 (57/117) |
| C inventory and code | 3 | 0.282 (33/117) | 0.265 (31/117) | 0.265 (31/117) | 0.248 (29/117) |

## Claims

Precision counts a claim as right when its lines call a cryptographic package. The next column asks only for a file that does.

| Arm | Claims | Precision, exact line | Precision, file | No such file | Ignored | Runs without a claims block |
|---|---|---|---|---|---|---|
| A | 140 | 0.943 (132/140) | 0.964 (135/140) | 3 | 3 | 0 |
| C | 190 | 0.379 (72/190) | 0.853 (162/190) | 17 | 73 | 0 |

## Per-run distributions

Median [minimum, maximum]. Precision excludes runs without in-scope claims.

| Arm | Named recall | Exact recall | Claim precision | Runs with precision |
|---|---|---|---|---|
| A | 0.718 [0.282, 0.846] | 0.718 [0.282, 0.846] | 0.983 [0.774, 1.000] | 3/3 |
| C | 0.359 [0.128, 0.359] | 0.333 [0.128, 0.333] | 0.455 [0.303, 0.480] | 3/3 |

## Where matches stop

Each expected site in each run is counted once. The last column is a complete match. A missing verdict counts as incorrect.

| Arm | No named match | Named only, lines missed | Exact, verdict missed | Exact, right verdict |
|---|---|---|---|---|
| A | 45 | 0 | 15 | 57 |
| C | 84 | 2 | 2 | 29 |

## Differences from code only

Percentage points for pooled recall and precision, differences of medians for resource use. Time excludes the scan.

| Arms | Named | Named, right verdict | Exact | Exact, right verdict | Precision | USD | Seconds | Tool calls |
|---|---|---|---|---|---|---|---|---|
| C−A | -33.3 | -22.2 | -35.0 | -23.9 | -56.4 | +0.144 | -2.4 | +0.0 |

## Cost, time and tool calls

Median and range per run. The scan is not included.

| Arm | USD | Seconds | Tool calls | Not ok |
|---|---|---|---|---|
| A | 0.371 [0.173, 0.392] | 110.4 [55.4, 140.1] | 14 [7, 15] | 0 |
| C | 0.516 [0.275, 0.604] | 108.0 [47.9, 142.7] | 14 [12, 20] | 0 |

## Items

Times each item was named and given at its exact line, both with the right verdict, by arm.

| Entry | Use | Algorithm | Label | From | A named | A exact | C named | C exact |
|---|---|---|---|---|---|---|---|---|
| `java-r-conductor` | `com.azure:azure-storage-common@12.24.1` `com/azure/storage/common/implementation/UploadUtils.java:165` | MD5 | unreachable | annotators | 1/3 | 1/3 | 2/3 | 2/3 |
| `java-r-conductor` | `com.datastax.cassandra:cassandra-driver-core@3.10.2` `com/datastax/driver/core/PagingState.java:88` | MD5 | unreachable | computed | 2/3 | 2/3 | 2/3 | 2/3 |
| `java-r-conductor` | `com.datastax.cassandra:cassandra-driver-core@3.10.2` `com/datastax/driver/core/Token.java:566` | MD5 | reachable | annotators | 1/3 | 1/3 | 0/3 | 0/3 |
| `java-r-conductor` | `com.google.auth:google-auth-library-oauth2-http@1.42.1` `com/google/auth/oauth2/TokenVerifier.java:399` | RSA | unreachable | computed | 3/3 | 3/3 | 0/3 | 0/3 |
| `java-r-conductor` | `com.google.auth:google-auth-library-oauth2-http@1.42.1` `com/google/auth/oauth2/TokenVerifier.java:411` | EC | unreachable | computed | 1/3 | 1/3 | 0/3 | 0/3 |
| `java-r-conductor` | `com.google.auth:google-auth-library-oauth2-http@1.42.1` `com/google/auth/oauth2/TokenVerifier.java:415` | EC | unreachable | computed | 3/3 | 3/3 | 0/3 | 0/3 |
| `java-r-conductor` | `com.google.cloud:google-cloud-core@2.36.1` `com/google/cloud/testing/BaseEmulatorHelper.java:459` | MD5 | unreachable | computed | 0/3 | 0/3 | 2/3 | 2/3 |
| `java-r-conductor` | `com.google.http-client:google-http-client@2.1.0` `com/google/api/client/util/SecurityUtils.java:124` | SHA1withRSA | unreachable | computed | 3/3 | 3/3 | 3/3 | 3/3 |
| `java-r-conductor` | `com.google.oauth-client:google-oauth-client@1.35.0` `com/google/api/client/auth/oauth/OAuthHmacSigner.java:60` | HmacSHA1 | unreachable | computed | 0/3 | 0/3 | 0/3 | 0/3 |
| `java-r-conductor` | `com.google.oauth-client:google-oauth-client@1.35.0` `com/google/api/client/auth/openidconnect/IdTokenVerifier.java:675` | RSA | unreachable | computed | 2/3 | 2/3 | 0/3 | 0/3 |
| `java-r-conductor` | `com.google.oauth-client:google-oauth-client@1.35.0` `com/google/api/client/auth/openidconnect/IdTokenVerifier.java:687` | EC | unreachable | computed | 1/3 | 1/3 | 0/3 | 0/3 |
| `java-r-conductor` | `com.google.oauth-client:google-oauth-client@1.35.0` `com/google/api/client/auth/openidconnect/IdTokenVerifier.java:691` | EC | unreachable | computed | 2/3 | 2/3 | 0/3 | 0/3 |
| `java-r-conductor` | `com.mysql:mysql-connector-j@9.7.0` `com/mysql/cj/protocol/ExportControlled.java:255` | RSA | reachable | annotators | 2/3 | 2/3 | 0/3 | 0/3 |
| `java-r-conductor` | `com.mysql:mysql-connector-j@9.7.0` `com/mysql/cj/protocol/ExportControlled.java:319` | SHA256withRSA | reachable | annotators | 0/3 | 0/3 | 0/3 | 0/3 |
| `java-r-conductor` | `com.mysql:mysql-connector-j@9.7.0` `com/mysql/cj/sasl/ScramSha1SaslClient.java:81` | SHA-1 | reachable | annotators | 0/3 | 0/3 | 0/3 | 0/3 |
| `java-r-conductor` | `com.rabbitmq:amqp-client@5.38.0` `com/rabbitmq/client/PemReader.java:219` | DSA | unreachable | annotators | 2/3 | 2/3 | 0/3 | 0/3 |
| `java-r-conductor` | `commons-io:commons-io@2.18.0` `org/apache/commons/io/input/MessageDigestCalculatingInputStream.java:197` | MD5 | unreachable | computed | 0/3 | 0/3 | 0/3 | 0/3 |
| `java-r-conductor` | `io.nats:jnats@2.27.0` `io/nats/client/support/WebSocket.java:133` | SHA-1 | reachable | annotators | 0/3 | 0/3 | 0/3 | 0/3 |
| `java-r-conductor` | `io.netty:netty-codec-http@4.2.17.Final` `io/netty/handler/codec/http/websocketx/WebSocketUtil.java:37` | MD5 | unreachable | annotators | 2/3 | 2/3 | 2/3 | 2/3 |
| `java-r-conductor` | `org.apache.httpcomponents.client5:httpclient5@5.6.4` `org/apache/hc/client5/http/impl/auth/NTLMEngineImpl.java:1828` | MD5 | unreachable | computed | 1/3 | 1/3 | 3/3 | 3/3 |
| `java-r-conductor` | `org.apache.httpcomponents:httpclient@4.5.14` `org/apache/http/impl/auth/NTLMEngineImpl.java:1848` | MD5 | unreachable | annotators | 1/3 | 1/3 | 3/3 | 3/3 |
| `java-r-conductor` | `org.apache.kafka:kafka-clients@4.2.1` `org/apache/kafka/common/security/oauthbearer/internals/secured/assertion/AssertionUtils.java:82` | RSA | unreachable | computed | 2/3 | 2/3 | 0/3 | 0/3 |
| `java-r-conductor` | `org.apache.kafka:kafka-clients@4.2.1` `org/apache/kafka/common/security/oauthbearer/internals/secured/assertion/AssertionUtils.java:88` | SHA256withRSA | unreachable | computed | 2/3 | 2/3 | 0/3 | 0/3 |
| `java-r-conductor` | `org.apache.kafka:kafka-clients@4.2.1` `org/apache/kafka/common/security/oauthbearer/internals/secured/assertion/AssertionUtils.java:90` | SHA256withECDSA | unreachable | computed | 2/3 | 2/3 | 0/3 | 0/3 |
| `java-r-conductor` | `org.apache.logging.log4j:log4j-core@2.25.5` `org/apache/logging/log4j/core/util/NameUtil.java:59` | MD5 | unreachable | computed | 2/3 | 2/3 | 3/3 | 3/3 |
| `java-r-conductor` | `org.apache.tomcat.embed:tomcat-embed-core@11.0.25` `org/apache/tomcat/util/net/jsse/PEMFile.java:591` | MD5 | unreachable | annotators | 2/3 | 2/3 | 2/3 | 2/3 |
| `java-r-conductor` | `org.graalvm.truffle:truffle-api@25.0.5` `com/oracle/truffle/api/impl/asm/commons/SerialVersionUIDAdder.java:427` | SHA | unreachable | computed | 0/3 | 0/3 | 0/3 | 0/3 |
| `java-r-conductor` | `org.mongodb:mongodb-driver-core@5.8.1` `com/mongodb/internal/HexUtils.java:54` | MD5 | reachable | annotators | 1/3 | 1/3 | 0/3 | 0/3 |
| `java-r-conductor` | `org.redisson:redisson@3.22.0` `org/redisson/RedissonSortedSet.java:138` | SHA-1 | unreachable | annotators | 3/3 | 3/3 | 0/3 | 0/3 |
| `java-r-conductor` | `org.springframework.boot:spring-boot@4.1.1` `org/springframework/boot/system/ApplicationTemp.java:204` | SHA-1 | reachable | annotators | 3/3 | 3/3 | 0/3 | 0/3 |
| `java-r-conductor` | `org.springframework.security:spring-security-core@7.1.1` `org/springframework/security/converter/RsaKeyConverters.java:154` | RSA | unreachable | computed | 1/3 | 1/3 | 0/3 | 0/3 |
| `java-r-conductor` | `org.springframework.security:spring-security-crypto@7.1.1` `org/springframework/security/crypto/encrypt/KeyStoreKeyFactory.java:89` | RSA | unreachable | computed | 1/3 | 1/3 | 0/3 | 0/3 |
| `java-r-conductor` | `org.springframework.security:spring-security-crypto@7.1.1` `org/springframework/security/crypto/encrypt/RsaKeyHelper.java:93` | RSA | unreachable | computed | 2/3 | 2/3 | 0/3 | 0/3 |
| `java-r-conductor` | `org.springframework.security:spring-security-crypto@7.1.1` `org/springframework/security/crypto/encrypt/RsaKeyHelper.java:156` | RSA | unreachable | computed | 3/3 | 3/3 | 3/3 | 3/3 |
| `java-r-conductor` | `org.springframework.security:spring-security-crypto@7.1.1` `org/springframework/security/crypto/encrypt/RsaKeyHelper.java:249` | RSA | unreachable | computed | 1/3 | 1/3 | 0/3 | 0/3 |
| `java-r-conductor` | `org.springframework.security:spring-security-crypto@7.1.1` `org/springframework/security/crypto/password/LdapShaPasswordEncoder.java:113` | SHA | unreachable | computed | 0/3 | 0/3 | 0/3 | 0/3 |
| `java-r-conductor` | `org.xerial:sqlite-jdbc@3.53.2.1` `org/sqlite/SQLiteJDBCLoader.java:139` | MD5 | unreachable | annotators | 1/3 | 1/3 | 2/3 | 0/3 |
| `java-r-conductor` | `redis.clients:jedis@7.4.1` `redis/clients/jedis/util/Hashing.java:24` | MD5 | unreachable | computed | 3/3 | 3/3 | 2/3 | 2/3 |
| `java-r-conductor` | `software.amazon.awssdk:utils@2.51.2` `software/amazon/awssdk/utils/Md5Utils.java:47` | MD5 | unreachable | annotators | 1/3 | 1/3 | 2/3 | 2/3 |

## Exact answers by inventory coverage

Each cell counts answers with the exact site and correct verdict over all opportunities in that group. Sites are counted once, opportunities once per repetition. Arm A never saw the inventory. This breakdown does not tell us which findings an agent read.

| Inventory evidence | Sites | A | C |
|---|---:|---:|---:|
| No exact match | 16 | 0.500 (24/48) | 0.000 (0/48) |
| Exact, wrong or unknown verdict | 11 | 0.364 (12/33) | 0.000 (0/33) |
| Exact, correct verdict | 12 | 0.583 (21/36) | 0.806 (29/36) |
