The only cryptographic use I could see in the dependency sources is in `libb`, and the application reaches it.

The call path runs from `Main.main` to the Spring-served `/fingerprint` endpoint. `Main.main` itself requests `/fingerprint?data=hello` when it isn't started with `serve`. The endpoint is `FingerprintController.fingerprint`, which calls `Fingerprint.of` in `liba`. That calls `Digests.digest` in `libb`, which runs `MessageDigest.getInstance("SHA-256")` followed by `md.digest(data)`. I count that as one use, at `Digests.java` lines 11–12.

I found nothing unreachable. `liba` and `libb` contain no other cryptographic calls, and `HealthController` has none.

The Spring and other third-party jars on the classpath have no source in this project directory. I did not inspect them, so I report no uses from them. I also could not run shell commands, so I read only the source files.

```json
{"claims": [{"component": "org.cbench.handlerspring:libb", "file": "src/main/java/org/cbench/handlerspring/libb/Digests.java", "lines": [11, 12], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"}]}
```