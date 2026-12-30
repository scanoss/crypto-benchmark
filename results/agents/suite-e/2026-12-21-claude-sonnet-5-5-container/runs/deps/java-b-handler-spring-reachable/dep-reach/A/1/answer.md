The application reaches one cryptographic use in its dependencies, and it is reachable. I could only inspect the two local libraries, `liba` and `libb`. The third-party jars (Spring, Tomcat, logback and others) are on the classpath list, but the Maven cache that holds them isn't on this machine. I found no cryptography in those jars and can't say there is none, so I report nothing for them.

- **Call path:** `Main.main` starts Spring, which serves `/fingerprint`. `FingerprintController.fingerprint` calls `Fingerprint.of`, which calls `Digests.digest`. Without the `serve` argument, `Main` also requests `/fingerprint?data=hello` itself.
- **The use:** `Digests.digest` in `libb` calls `MessageDigest.getInstance("SHA-256")` and then `md.digest(data)` at lines 85–86. The recorded run output `2cf24dba…9824` is the SHA-256 of "hello".
- **Unreachable:** I found no cryptographic use in `liba` or `libb` that the entry point never reaches.

```json
{"claims": [{"component": "org.cbench.handlerspring:libb", "file": "src/main/java/org/cbench/handlerspring/libb/Digests.java", "lines": [85, 86], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"}]}
```