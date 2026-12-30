The only cryptography I could see in the dependencies is one SHA-256 hash in `libb`, and the application reaches it.

- **Call path:** `Main.main` starts Spring. A request to `/fingerprint` runs `FingerprintController.fingerprint`, which calls `Fingerprint.of` in `liba`. That calls `Digests.digest` in `libb`.
- **The use:** `Digests.java` lines 11–12 call `MessageDigest.getInstance("SHA-256")` and then `md.digest(data)`. I report them as one claim.
- **Unreachable uses:** I found none. `liba` and `libb` contain no other cryptographic calls.
- **Not checked:** I could not inspect the third-party jars. The Maven repository named in `classpath.txt` isn't on this machine. That covers Spring, Tomcat, Logback, Jackson and SnakeYAML. Any cryptography inside them is unreported, whether reachable or not.

```json
{"claims": [{"component": "org.cbench.handlerspring:libb", "file": "src/main/java/org/cbench/handlerspring/libb/Digests.java", "lines": [11, 12], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"}]}
```