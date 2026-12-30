I can give a verdict for 56 of the 96 findings. For the other 40, the scanner marked reachability "unknown", and I left them out.

**Reachable (1 use):**
- `libb@1.0.0`, `Digests.java:11`, is a `MessageDigest.getInstance` call. This is the only use the scanner could trace from the application's entry point.

**Unreachable (55 findings, grouped into the claims below):**
- **logback:** the SSL socket server and appender code, `SSLContextFactoryBean`, `SecureRandomFactoryBean` and `MD5Util` (MD5).
- **tomcat-embed-core:** `SecretKeyCredentialHandler`, `SSLValve`, parts of `PEMFile` (Cipher, KeyFactory, SecretKeyFactory, digest and certificate parsing), and the OpenSSL `X509Certificate.verify` calls.
- **tomcat-embed-websocket:** `DigestAuthenticator`, `Util` and `WsWebSocketContainer`.
- **spring-boot, spring-boot-autoconfigure, spring-boot-tomcat and spring-core:** the SSL/PEM parsing code, `CertificateMatcher` (Signature), `ApplicationTemp`, `AlternativeJdkIdGenerator` and `DigestUtils`.

**Not classified:** these are mostly Tomcat's TLS, session-ID, digest and certificate code.
- Their reachability is "unknown", so I can't say whether a call path exists.
- The affected files include `SessionIdGeneratorBase`, `JSSESSLContext`, `SSLUtilBase`, `ConcurrentMessageDigest`, the OpenSSL contexts and `JNDIRealm`.
- Tomcat is the embedded web server, so some of this code probably runs at startup. I haven't confirmed that, so I haven't claimed it.

I took the verdicts from the scanner's reachability field and didn't trace call paths myself. For most findings the scanner doesn't fix the algorithm, so the claims say "unknown". I did not open the source files to read the algorithm strings.

```json
{"claims": [
{"component":"pkg:maven/org.cbench.handlerspring/libb@1.0.0","file":"org/cbench/handlerspring/libb/Digests.java","lines":[11,11],"algorithm":"unknown","what":"hash","verdict":"reachable"},
{"component":"pkg:maven/ch.qos.logback/logback-classic@1.5.38","file":"ch/qos/logback/classic/net/SimpleSSLSocketServer.java","lines":[91,91],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:maven/ch.qos.logback/logback-classic@1.5.38","file":"ch/qos/logback/classic/net/SimpleSocketServer.java","lines":[100,100],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:maven/ch.qos.logback/logback-core@1.5.38","file":"ch/qos/logback/core/net/AbstractSSLSocketAppender.java","lines":[61,61],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:maven/ch.qos.logback/logback-core@1.5.38","file":"ch/qos/logback/core/net/AbstractSocketAppender.java","lines":[235,235],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:maven/ch.qos.logback/logback-core@1.5.38","file":"ch/qos/logback/core/net/ssl/SSLContextFactoryBean.java","lines":[80,80],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:maven/ch.qos.logback/logback-core@1.5.38","file":"ch/qos/logback/core/net/ssl/SSLContextFactoryBean.java","lines":[81,81],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:maven/ch.qos.logback/logback-core@1.5.38","file":"ch/qos/logback/core/net/ssl/SecureRandomFactoryBean.java","lines":[49,49],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"pkg:maven/ch.qos.logback/logback-core@1.5.38","file":"ch/qos/logback/core/net/ssl/SecureRandomFactoryBean.java","lines":[50,50],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"pkg:maven/ch.qos.logback/logback-core@1.5.38","file":"ch/qos/logback/core/util/MD5Util.java","lines":[29,29],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/catalina/realm/SecretKeyCredentialHandler.java","lines":[73,73],"algorithm":"PBKDF2","what":"other","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/catalina/valves/SSLValve.java","lines":[251,251],"algorithm":"unknown","what":"certificate","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/jsse/PEMFile.java","lines":[124,124],"algorithm":"unknown","what":"certificate","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/jsse/PEMFile.java","lines":[329,329],"algorithm":"unknown","what":"certificate","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/jsse/PEMFile.java","lines":[406,408],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/jsse/PEMFile.java","lines":[527,528],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/jsse/PEMFile.java","lines":[566,566],"algorithm":"unknown","what":"key","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/jsse/PEMFile.java","lines":[574,574],"algorithm":"unknown","what":"key","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/jsse/PEMFile.java","lines":[593,593],"algorithm":"unknown","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/jsse/PEMFile.java","lines":[615,615],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/openssl/OpenSSLX509Certificate.java","lines":[145,145],"algorithm":"unknown","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/openssl/panama/OpenSSLX509Certificate.java","lines":[145,145],"algorithm":"unknown","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/AbstractEndpoint.java","lines":[722,722],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/SSLContextWrapper.java","lines":[70,70],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/jsse/JSSESSLContext.java","lines":[71,71],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-websocket@11.0.27","file":"org/apache/tomcat/websocket/DigestAuthenticator.java","lines":[158,158],"algorithm":"unknown","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-websocket@11.0.27","file":"org/apache/tomcat/websocket/Util.java","lines":[141,141],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-websocket@11.0.27","file":"org/apache/tomcat/websocket/Util.java","lines":[150,150],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-websocket@11.0.27","file":"org/apache/tomcat/websocket/WsWebSocketContainer.java","lines":[979,979],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework.boot/spring-boot-autoconfigure@4.1.2","file":"org/springframework/boot/autoconfigure/ssl/CertificateMatcher.java","lines":[54,54],"algorithm":"unknown","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework.boot/spring-boot-tomcat@4.1.2","file":"org/springframework/boot/tomcat/SslConnectorCustomizer.java","lines":[138,138],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework.boot/spring-boot@4.1.2","file":"org/springframework/boot/ssl/SslManagerBundle.java","lines":[73,73],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework.boot/spring-boot@4.1.2","file":"org/springframework/boot/ssl/pem/PemCertificateParser.java","lines":[77,77],"algorithm":"unknown","what":"certificate","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework.boot/spring-boot@4.1.2","file":"org/springframework/boot/ssl/pem/PemPrivateKeyParser.java","lines":[244,244],"algorithm":"unknown","what":"key","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework.boot/spring-boot@4.1.2","file":"org/springframework/boot/ssl/pem/PemPrivateKeyParser.java","lines":[253,253],"algorithm":"unknown","what":"key","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework.boot/spring-boot@4.1.2","file":"org/springframework/boot/ssl/pem/PemPrivateKeyParser.java","lines":[442,447],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework.boot/spring-boot@4.1.2","file":"org/springframework/boot/ssl/pem/PemSslStoreBundle.java","lines":[122,122],"algorithm":"unknown","what":"certificate","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework.boot/spring-boot@4.1.2","file":"org/springframework/boot/system/ApplicationTemp.java","lines":[192,192],"algorithm":"unknown","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework/spring-core@7.0.10","file":"org/springframework/util/AlternativeJdkIdGenerator.java","lines":[42,42],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework/spring-core@7.0.10","file":"org/springframework/util/DigestUtils.java","lines":[115,115],"algorithm":"unknown","what":"hash","verdict":"unreachable"}
]}
```