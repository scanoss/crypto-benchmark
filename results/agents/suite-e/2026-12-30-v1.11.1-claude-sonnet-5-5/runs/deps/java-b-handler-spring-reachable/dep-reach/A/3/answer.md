I could only inspect the project directory. The Maven repository holding the Spring, Tomcat and logging jars is outside it, and reads there were denied. So my findings cover the two local libraries, `liba` and `libb`, and I did not check any third-party jar for crypto calls.

**Reachable**
- `libb` `Digests.digest` calls `MessageDigest.getInstance("SHA-256")` and `md.digest(data)` (lines 85–86). The call path from `Main.main` is:
  - `Main.main` starts Spring and then sends a request to `/fingerprint`.
  - `FingerprintController.fingerprint` handles it.
  - `Fingerprint.of` in `liba` calls `Digests.digest` in `libb`.
- I report this once, as a single hash use spanning lines 85–86.

**Unreachable**
- I found no cryptographic use in a local dependency that the application never calls. `liba` has no crypto call of its own. It only delegates to `libb`.

**Not checked**
- Spring Boot, Spring, Tomcat, logback, log4j, snakeyaml and jackson. These may contain crypto calls, such as Tomcat TLS or digest code. I did not read them, so I report none.

To cover those jars, add the Maven repository directory with `/add-dir`. I would then look for their crypto calls and check which ones the app reaches.

```json
{"claims": [{"component": "pkg:maven/org.cbench.handlerspring/libb@1.0.0", "file": "src/main/java/org/cbench/handlerspring/libb/Digests.java", "lines": [85, 86], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"}]}
```