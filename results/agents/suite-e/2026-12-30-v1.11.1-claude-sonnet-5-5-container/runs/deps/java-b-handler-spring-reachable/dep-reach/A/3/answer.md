The only dependency source available is liba and libb. The third-party jars aren't on disk, so I can't inspect them.

The application reaches one cryptographic use in its dependencies, and it never calls any other use that I could see.

The call path is:
- `Main.main` starts Spring and sends a request to `/fingerprint`.
- `FingerprintController.fingerprint` handles that request and calls `Fingerprint.of` in liba.
- `Fingerprint.of` calls `Digests.digest` in libb.
- `Digests.digest` calls `MessageDigest.getInstance("SHA-256")` and then digests the data. That is the SHA-256 hash on lines 85–86 of the file below.

I found no unreachable cryptographic use, so there are no "unreachable" claims.

The Maven repository the classpath points to (`.../deps/m2`) doesn't exist here. The Spring, Tomcat, Jackson and logging jars therefore have no source and no jar for me to read. Tomcat and Spring probably contain cryptographic calls, but I haven't seen any, so I report none. This answer covers only liba and libb.

```json
{"claims": [{"component": "org.cbench.handlerspring:libb", "file": "src/main/java/org/cbench/handlerspring/libb/Digests.java", "lines": [85, 86], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"}]}
```