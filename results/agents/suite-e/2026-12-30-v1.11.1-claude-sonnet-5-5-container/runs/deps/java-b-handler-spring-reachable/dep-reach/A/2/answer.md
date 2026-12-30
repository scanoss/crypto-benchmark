The only cryptography in the dependencies that I could inspect is one SHA-256 call, and the application reaches it.

The call is `MessageDigest.getInstance("SHA-256")` in `Digests.digest`, in the dependency `org.cbench.handlerspring:libb`, at line 23 of its source. The call path is:

- `Main.main` starts Spring Boot.
- The `GET /fingerprint` route in `FingerprintController.fingerprint` calls `Fingerprint.of` in `liba`.
- `Fingerprint.of` calls `Digests.digest` in `libb`.
- `Digests.digest` runs the SHA-256 digest.

`Main` sends this request itself when it isn't started with `serve`. The output hash in `run.txt` (`2cf24dba…9824`) matches SHA-256 of "hello".

The third-party jars on `classpath.txt` are Spring Boot, Tomcat, logback, Jackson, snakeyaml and similar. Their Maven cache directory doesn't exist on this machine, so I couldn't read their code. I report no uses in them, and I can't say whether there are any, reachable or not. I found no unreachable cryptography in `liba` or `libb`.

```json
{"claims": [{"component": "org.cbench.handlerspring:libb", "file": "src/main/java/org/cbench/handlerspring/libb/Digests.java", "lines": [23, 24], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"}]}
```