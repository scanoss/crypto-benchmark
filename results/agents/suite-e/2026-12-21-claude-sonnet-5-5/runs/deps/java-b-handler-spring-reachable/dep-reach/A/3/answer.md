I found one cryptographic use in the application's dependencies, and it is reachable from the entry point.

- **Call path:** `Main.main` starts Spring and serves `/fingerprint`. `FingerprintController.fingerprint` (line 14) calls `Fingerprint.of`, which calls `Digests.digest`. That method calls `MessageDigest.getInstance("SHA-256")` and then `md.digest(data)`.
- **Where it is:** `libb`, in `Digests.java`, lines 85–86. I report it as one SHA-256 hash use.
- **Unreachable:** I found no cryptography that the application never calls. `liba` (`Fingerprint.java`) only passes the data on to `libb`.

I did not check the third-party Spring, Tomcat, Jackson and logging jars, so I can't say what cryptography they contain, reachable or not. Only `liba` and `libb` have source in the project directory, and my command to list the other jars in the Maven repository was denied. Those jars may contain cryptography, for example in Tomcat's TLS support, that this answer leaves out.

```json
{"claims": [{"component": "org.cbench.handlerspring:libb", "file": "src/main/java/org/cbench/handlerspring/libb/Digests.java", "lines": [85, 86], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"}]}
```