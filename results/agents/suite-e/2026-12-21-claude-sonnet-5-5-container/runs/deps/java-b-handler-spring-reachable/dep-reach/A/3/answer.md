The only cryptographic use I could see in the dependencies is one SHA-256 hash in `libb`, and the application reaches it.

**Call path:** `Main.main` starts Spring. A request to `/fingerprint` runs `FingerprintController.fingerprint`, which calls `Fingerprint.of` in `liba`. That calls `Digests.digest` in `libb`, which runs `MessageDigest.getInstance("SHA-256")` and `md.digest(data)`.

**Reachable:** the SHA-256 hash in `libb`, at lines 23–24 of `Digests.java`. In the default run, `Main` itself sends a request to `/fingerprint?data=hello`. The recorded output in `run.txt` is the SHA-256 of "hello".

**Unreachable:** nothing, in what I could inspect. `Fingerprint.java` in `liba` only delegates to `Digests` and has no cryptographic call of its own.

**Not inspected:** the Spring Boot, Tomcat, Jackson and logging jars in `classpath.txt`. The Maven cache they point to is not on this machine, so I had no source for them. I report no use from them, and I can't say whether they contain any.

```json
{"claims": [{"component": "org.cbench.handlerspring:libb", "file": "src/main/java/org/cbench/handlerspring/libb/Digests.java", "lines": [23, 24], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"}]}
```