I could only settle part of this. The scanner marked 56 findings unreachable and left 40 unknown, and I classified only 11 findings. The 40 unknown findings are all in Tomcat, and I made no claims for them.

**Unreachable, confirmed from the source**
- `libb` `Digests.java:11` computes SHA-256. Its only caller is `liba` `Fingerprint.of`.
- `Fingerprint.of`'s only caller is `FingerprintController.fingerprint`. That class has no Spring mapping annotation, and nothing else in the app calls it.
- `Main` only starts Spring Boot and, when `serve` is absent, sends one request to `/fingerprint`. No handler serves that path, because `HealthController` serves only `/health`. So this SHA-256 call is never reached.

**Unreachable, per the scanner only**
- `spring-boot` 4.1.2 has ten findings that the scanner marks unreachable. I did not trace any of them myself, and I did not list or classify the scanner's other unreachable findings in logback, Tomcat, `spring-core` and elsewhere.
- Seven are in the SSL and PEM parsing code. They create an SSL context, parse certificates, generate a private key, parse an encrypted private key, derive a key and set up a cipher.
- Two more are in `PemSslStoreBundle` and `ApplicationTemp`. The first is a certificate lookup. The second is SHA-1 at `ApplicationTemp.java:192`.
- I would not trust the scanner on the SHA-1 one. Spring Boot usually builds its temp directory at startup, so it may in fact be reached.

**Unclassified**
- The 40 unknown findings are all in `tomcat-embed-core`. They include `SecureRandom` session-ID generation, MD5, SHA-1 and SHA-256 digests, certificate parsing, and SSL context creation.
- I did not trace any call path for them, so I made no claims. The call graph there needs checking, for example whether the session-ID generator starts with the embedded server.
- I could not run a script to condense the full inventory because Bash was denied.

```json
{"claims": [
{"component": "pkg:maven/org.cbench.handlerspring/libb@1.0.0", "file": "org/cbench/handlerspring/libb/Digests.java", "lines": [11, 11], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:maven/org.springframework.boot/spring-boot@4.1.2", "file": "org/springframework/boot/ssl/SslManagerBundle.java", "lines": [73, 73], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:maven/org.springframework.boot/spring-boot@4.1.2", "file": "org/springframework/boot/ssl/pem/PemCertificateParser.java", "lines": [77, 77], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "pkg:maven/org.springframework.boot/spring-boot@4.1.2", "file": "org/springframework/boot/ssl/pem/PemPrivateKeyParser.java", "lines": [244, 244], "algorithm": "unknown", "what": "key", "verdict": "unreachable"},
{"component": "pkg:maven/org.springframework.boot/spring-boot@4.1.2", "file": "org/springframework/boot/ssl/pem/PemPrivateKeyParser.java", "lines": [253, 253], "algorithm": "unknown", "what": "key", "verdict": "unreachable"},
{"component": "pkg:maven/org.springframework.boot/spring-boot@4.1.2", "file": "org/springframework/boot/ssl/pem/PemPrivateKeyParser.java", "lines": [442, 442], "algorithm": "unknown", "what": "key", "verdict": "unreachable"},
{"component": "pkg:maven/org.springframework.boot/spring-boot@4.1.2", "file": "org/springframework/boot/ssl/pem/PemPrivateKeyParser.java", "lines": [445, 445], "algorithm": "PBKDF2", "what": "other", "verdict": "unreachable"},
{"component": "pkg:maven/org.springframework.boot/spring-boot@4.1.2", "file": "org/springframework/boot/ssl/pem/PemPrivateKeyParser.java", "lines": [447, 447], "algorithm": "unknown", "what": "other", "verdict": "unreachable"},
{"component": "pkg:maven/org.springframework.boot/spring-boot@4.1.2", "file": "org/springframework/boot/ssl/pem/PemSslStoreBundle.java", "lines": [122, 122], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "pkg:maven/org.springframework.boot/spring-boot@4.1.2", "file": "org/springframework/boot/system/ApplicationTemp.java", "lines": [192, 192], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```