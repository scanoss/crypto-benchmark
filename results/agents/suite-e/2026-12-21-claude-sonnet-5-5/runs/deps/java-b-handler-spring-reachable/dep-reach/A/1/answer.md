The only cryptographic use I found in the dependencies is a SHA-256 hash in `libb`, and the application reaches it.

The call path is:
- `Main.main` starts Spring Boot.
- A request to `/fingerprint` runs `FingerprintController.fingerprint`.
- That calls `Fingerprint.of` in `liba`.
- That calls `Digests.digest` in `libb`.
- That runs `MessageDigest.getInstance("SHA-256")` and `md.digest(data)`.

The default no-argument run of `Main` also sends one request to `/fingerprint`, so it takes the same path. `HealthController` does no cryptography.

I found no unreachable cryptography. The two dependencies I could read, `liba` and `libb`, have one cryptographic call between them. I did not inspect the Spring jars from `classpath.txt`, because no Spring source files were available and I had no way to open the jars. Any cryptography inside Spring is therefore not covered. My shell access was also denied, so I listed files and read sources with the file tools only.

The claim sits on line 11, where `MessageDigest.getInstance("SHA-256")` creates the digest object. The `md.digest(data)` call on line 12 is the same use, so I report it once.

```json
{"claims": [{"component": "org.cbench.handlerspring:libb", "file": "src/main/java/org/cbench/handlerspring/libb/Digests.java", "lines": [11, 12], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"}]}
```