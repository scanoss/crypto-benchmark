Only one cryptographic use in the dependencies has a call path from the application's entry point. That is the SHA-256 hash in `libb`. The scanner found no path to 55 other uses, which I marked unreachable. It couldn't decide on 40 more, so I left those out of the claims.

**Reachable**
- `libb` `Digests.java:11` calls `MessageDigest.getInstance("SHA-256")`. The path is `liba` `Fingerprint.of` → `libb` `Digests.digest` → `MessageDigest.getInstance`.

**Unreachable** (no call path from the entry point)
- **logback-core:** MD5 in `MD5Util` and SHA1PRNG `SecureRandom` in `SecureRandomFactoryBean`.
- **tomcat-embed-core:**
  - Hashing, ciphers and key derivation in `PEMFile`: MD5, AES/DES-CBC `Cipher` calls, and `SecretKeyFactory`.
  - PBKDF2 in `SecretKeyCredentialHandler`.
  - Certificate `verify` in the two `OpenSSLX509Certificate` classes.
- **tomcat-embed-websocket:** the `DigestAuthenticator` `MessageDigest` call and the SHA1PRNG `SecureRandom` calls in `Util`.
- **spring-boot:** SHA-1 in `ApplicationTemp`, plus the `Cipher` and `SecretKeyFactory` calls in `PemPrivateKeyParser`.
- **spring-boot-autoconfigure:** `Signature.getInstance` in `CertificateMatcher`.
- **spring-core:** the MD5 `MessageDigest` in `DigestUtils` and the `SecureRandom` in `AlternativeJdkIdGenerator`.

**Left out of the claims**
- **Unknown reachability (40 findings):** The scanner couldn't decide these. Most are in Tomcat: `AbstractResource`, `AbstractEndpoint`, `ConcurrentMessageDigest`, `SessionIdGeneratorBase` and `OpenSSLLibrary`. I saw no call path for them, so I made no verdict.
- **TLS and certificate findings:** Most of the 61 findings with no algorithm are TLS protocol and certificate-handling calls. I did not list them individually, so the unreachable list above is not exhaustive.
- **Logback SSL findings:** Two of these (`SimpleSSLSocketServer` and `SimpleSocketServer`) are unreachable. I did not list them as claims.

```json
{"claims": [
{"component":"pkg:maven/org.cbench.handlerspring/libb@1.0.0","file":"org/cbench/handlerspring/libb/Digests.java","lines":[11,11],"algorithm":"SHA-256","what":"hash","verdict":"reachable"},
{"component":"pkg:maven/ch.qos.logback/logback-core@1.5.38","file":"ch/qos/logback/core/util/MD5Util.java","lines":[29,29],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/ch.qos.logback/logback-core@1.5.38","file":"ch/qos/logback/core/net/ssl/SecureRandomFactoryBean.java","lines":[49,49],"algorithm":"SHA1PRNG","what":"other","verdict":"unreachable"},
{"component":"pkg:maven/ch.qos.logback/logback-core@1.5.38","file":"ch/qos/logback/core/net/ssl/SecureRandomFactoryBean.java","lines":[50,50],"algorithm":"SHA1PRNG","what":"other","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/jsse/PEMFile.java","lines":[593,593],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/jsse/PEMFile.java","lines":[407,407],"algorithm":"AES","what":"other","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/jsse/PEMFile.java","lines":[407,407],"algorithm":"DES","what":"other","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/jsse/PEMFile.java","lines":[527,527],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/jsse/PEMFile.java","lines":[615,615],"algorithm":"PBKDF2","what":"other","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/catalina/realm/SecretKeyCredentialHandler.java","lines":[73,73],"algorithm":"PBKDF2","what":"other","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/openssl/OpenSSLX509Certificate.java","lines":[145,145],"algorithm":"unknown","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/openssl/panama/OpenSSLX509Certificate.java","lines":[145,145],"algorithm":"unknown","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-websocket@11.0.27","file":"org/apache/tomcat/websocket/DigestAuthenticator.java","lines":[158,158],"algorithm":"unknown","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-websocket@11.0.27","file":"org/apache/tomcat/websocket/Util.java","lines":[141,141],"algorithm":"SHA1PRNG","what":"other","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-websocket@11.0.27","file":"org/apache/tomcat/websocket/Util.java","lines":[150,150],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework.boot/spring-boot@4.1.2","file":"org/springframework/boot/system/ApplicationTemp.java","lines":[192,192],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework.boot/spring-boot@4.1.2","file":"org/springframework/boot/ssl/pem/PemPrivateKeyParser.java","lines":[445,445],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework.boot/spring-boot@4.1.2","file":"org/springframework/boot/ssl/pem/PemPrivateKeyParser.java","lines":[447,447],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework.boot/spring-boot-autoconfigure@4.1.2","file":"org/springframework/boot/autoconfigure/ssl/CertificateMatcher.java","lines":[54,54],"algorithm":"unknown","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework/spring-core@7.0.10","file":"org/springframework/util/DigestUtils.java","lines":[115,115],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework/spring-core@7.0.10","file":"org/springframework/util/AlternativeJdkIdGenerator.java","lines":[42,42],"algorithm":"unknown","what":"other","verdict":"unreachable"}
]}
```