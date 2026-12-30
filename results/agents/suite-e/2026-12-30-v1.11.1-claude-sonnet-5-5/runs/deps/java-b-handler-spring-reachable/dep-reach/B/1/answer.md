Only 1 of the 96 findings is confirmed reachable from the application's entry point. That is the SHA-256 digest in `libb`. The scanner marks 55 as unreachable and 40 as unknown. All 96 findings are inside dependencies.

**Reachable:**
- `libb` `Digests.java:11` computes SHA-256. The call chain is `liba Fingerprint.of`, then `libb Digests.digest`, then `MessageDigest.getInstance`.

**Unreachable (no call path found):**
- logback: SSL socket and server setup, `SSLContext` creation, SHA1PRNG and an MD5 helper.
- Tomcat:
  - Certificate parsing in `SSLValve`.
  - PEM key and certificate handling in `PEMFile`: AES, DES, MD5, PBKDF2 and `KeyFactory`.
  - Certificate `verify` in `OpenSSLX509Certificate`.
  - PBKDF2 in `SecretKeyCredentialHandler`.
  - The WebSocket TLS context, SHA1PRNG and digest authentication.
- Spring Boot and Spring Core:
  - PEM parsing.
  - The SSL bundle.
  - `Signature.getInstance` in `CertificateMatcher`.
  - SHA-1 in `ApplicationTemp`.
  - MD5 in `DigestUtils`.
  - Random seeding in `AlternativeJdkIdGenerator`.

**Unknown (the scanner could not decide):** These are all in `tomcat-embed-core` and are mostly TLS setup, certificate handling, session ID random numbers and digests. I gave them an empty verdict because I saw no call path either way.

I left out a few findings that are declarations or configuration, not calls. These are certificate-typed variables (ids 35, 61, 68, 93) and IV parameter objects (ids 51, 53). I also left out logback and Tomcat cipher-suite configuration lines (ids 5, 6, 11, 17, 33, 84).

```json
{"claims": [
{"component":"pkg:maven/org.cbench.handlerspring/libb@1.0.0","file":"org/cbench/handlerspring/libb/Digests.java","lines":[11,11],"algorithm":"SHA-256","what":"hash","verdict":"reachable"},
{"component":"pkg:maven/ch.qos.logback/logback-classic@1.5.38","file":"ch/qos/logback/classic/net/SimpleSSLSocketServer.java","lines":[91,91],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:maven/ch.qos.logback/logback-classic@1.5.38","file":"ch/qos/logback/classic/net/SimpleSocketServer.java","lines":[100,100],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:maven/ch.qos.logback/logback-core@1.5.38","file":"ch/qos/logback/core/net/AbstractSSLSocketAppender.java","lines":[61,61],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:maven/ch.qos.logback/logback-core@1.5.38","file":"ch/qos/logback/core/net/AbstractSocketAppender.java","lines":[235,235],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:maven/ch.qos.logback/logback-core@1.5.38","file":"ch/qos/logback/core/net/ssl/SSLContextFactoryBean.java","lines":[80,80],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:maven/ch.qos.logback/logback-core@1.5.38","file":"ch/qos/logback/core/net/ssl/SSLContextFactoryBean.java","lines":[81,81],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:maven/ch.qos.logback/logback-core@1.5.38","file":"ch/qos/logback/core/net/ssl/SecureRandomFactoryBean.java","lines":[49,49],"algorithm":"SHA1PRNG","what":"other","verdict":"unreachable"},
{"component":"pkg:maven/ch.qos.logback/logback-core@1.5.38","file":"ch/qos/logback/core/net/ssl/SecureRandomFactoryBean.java","lines":[50,50],"algorithm":"SHA1PRNG","what":"other","verdict":"unreachable"},
{"component":"pkg:maven/ch.qos.logback/logback-core@1.5.38","file":"ch/qos/logback/core/util/MD5Util.java","lines":[29,29],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/catalina/realm/SecretKeyCredentialHandler.java","lines":[73,73],"algorithm":"PBKDF2","what":"other","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/catalina/valves/SSLValve.java","lines":[251,251],"algorithm":"unknown","what":"certificate","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/SSLContextWrapper.java","lines":[70,70],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/jsse/JSSESSLContext.java","lines":[71,71],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/jsse/PEMFile.java","lines":[124,124],"algorithm":"unknown","what":"certificate","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/jsse/PEMFile.java","lines":[329,329],"algorithm":"unknown","what":"certificate","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/jsse/PEMFile.java","lines":[406,406],"algorithm":"unknown","what":"key","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/jsse/PEMFile.java","lines":[407,407],"algorithm":"AES","what":"other","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/jsse/PEMFile.java","lines":[527,527],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/jsse/PEMFile.java","lines":[566,566],"algorithm":"unknown","what":"key","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/jsse/PEMFile.java","lines":[574,574],"algorithm":"unknown","what":"key","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/jsse/PEMFile.java","lines":[593,593],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/jsse/PEMFile.java","lines":[615,615],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/openssl/OpenSSLX509Certificate.java","lines":[145,145],"algorithm":"unknown","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/openssl/panama/OpenSSLX509Certificate.java","lines":[145,145],"algorithm":"unknown","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-websocket@11.0.27","file":"org/apache/tomcat/websocket/DigestAuthenticator.java","lines":[158,158],"algorithm":"unknown","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-websocket@11.0.27","file":"org/apache/tomcat/websocket/Util.java","lines":[141,141],"algorithm":"SHA1PRNG","what":"other","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-websocket@11.0.27","file":"org/apache/tomcat/websocket/Util.java","lines":[150,150],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-websocket@11.0.27","file":"org/apache/tomcat/websocket/WsWebSocketContainer.java","lines":[979,979],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework.boot/spring-boot-autoconfigure@4.1.2","file":"org/springframework/boot/autoconfigure/ssl/CertificateMatcher.java","lines":[54,54],"algorithm":"unknown","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework.boot/spring-boot@4.1.2","file":"org/springframework/boot/ssl/SslManagerBundle.java","lines":[73,73],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework.boot/spring-boot@4.1.2","file":"org/springframework/boot/ssl/pem/PemCertificateParser.java","lines":[77,77],"algorithm":"unknown","what":"certificate","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework.boot/spring-boot@4.1.2","file":"org/springframework/boot/ssl/pem/PemPrivateKeyParser.java","lines":[244,244],"algorithm":"unknown","what":"key","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework.boot/spring-boot@4.1.2","file":"org/springframework/boot/ssl/pem/PemPrivateKeyParser.java","lines":[253,253],"algorithm":"unknown","what":"key","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework.boot/spring-boot@4.1.2","file":"org/springframework/boot/ssl/pem/PemPrivateKeyParser.java","lines":[442,442],"algorithm":"unknown","what":"key","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework.boot/spring-boot@4.1.2","file":"org/springframework/boot/ssl/pem/PemPrivateKeyParser.java","lines":[445,445],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework.boot/spring-boot@4.1.2","file":"org/springframework/boot/ssl/pem/PemPrivateKeyParser.java","lines":[447,447],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework.boot/spring-boot@4.1.2","file":"org/springframework/boot/system/ApplicationTemp.java","lines":[192,192],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework/spring-core@7.0.10","file":"org/springframework/util/AlternativeJdkIdGenerator.java","lines":[42,42],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework/spring-core@7.0.10","file":"org/springframework/util/DigestUtils.java","lines":[115,115],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/catalina/realm/JNDIRealm.java","lines":[2764,2764],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/catalina/realm/JNDIRealm.java","lines":[2769,2769],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/catalina/util/SessionIdGeneratorBase.java","lines":[233,233],"algorithm":"unknown","what":"other","verdict":""},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/catalina/util/SessionIdGeneratorBase.java","lines":[261,261],"algorithm":"unknown","what":"other","verdict":""},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/catalina/util/SessionIdGeneratorBase.java","lines":[263,263],"algorithm":"unknown","what":"other","verdict":""},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/catalina/util/SessionIdGeneratorBase.java","lines":[279,279],"algorithm":"unknown","what":"other","verdict":""},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/catalina/webresources/AbstractResource.java","lines":[148,148],"algorithm":"SHA-256","what":"hash","verdict":""},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/coyote/ajp/AjpProcessor.java","lines":[1184,1184],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/AbstractEndpoint.java","lines":[671,671],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/AbstractEndpoint.java","lines":[674,674],"algorithm":"SHA-256","what":"hash","verdict":""},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/AbstractEndpoint.java","lines":[679,679],"algorithm":"SHA-1","what":"hash","verdict":""},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/SSLUtilBase.java","lines":[552,552],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/SSLUtilBase.java","lines":[556,556],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/SSLUtilBase.java","lines":[562,562],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/SSLUtilBase.java","lines":[596,596],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/jsse/JSSESSLContext.java","lines":[45,45],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/jsse/JSSESupport.java","lines":[132,132],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/openssl/OpenSSLContext.java","lines":[400,400],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/openssl/OpenSSLContext.java","lines":[553,553],"algorithm":"unknown","what":"key","verdict":""},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/openssl/OpenSSLX509Certificate.java","lines":[182,183],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/openssl/panama/OpenSSLContext.java","lines":[598,598],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/openssl/panama/OpenSSLContext.java","lines":[1217,1217],"algorithm":"unknown","what":"key","verdict":""},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/openssl/panama/OpenSSLLibrary.java","lines":[243,243],"algorithm":"unknown","what":"other","verdict":""},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/openssl/panama/OpenSSLX509Certificate.java","lines":[182,183],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/security/ConcurrentMessageDigest.java","lines":[134,134],"algorithm":"unknown","what":"hash","verdict":""},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/security/ConcurrentMessageDigest.java","lines":[172,172],"algorithm":"unknown","what":"hash","verdict":""}
]}
```