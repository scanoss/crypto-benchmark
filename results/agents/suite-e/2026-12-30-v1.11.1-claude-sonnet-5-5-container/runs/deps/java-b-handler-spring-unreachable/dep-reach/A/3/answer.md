The only cryptographic use I could see in the dependencies is a SHA-256 hash in `libb`, and the application never reaches it from its entry point.

**The use:** `Digests.digest` in `libb` (`org.cbench.handlerspring:libb`) calls `MessageDigest.getInstance("SHA-256")` on line 80 and `md.digest(data)` on line 81. The `liba` library calls it from `Fingerprint.of`.

**Why it is unreachable:**
- The only caller of `Fingerprint.of` is `FingerprintController.fingerprint`.
- `FingerprintController` has no `@RestController` or `@GetMapping` annotation, so Spring never registers it as a handler.
- `Main` only starts Spring and sends one request to `/fingerprint?data=hello`. The recorded run in `run.txt` shows that request returned `404 Not Found`.
- Nothing else calls `FingerprintController.fingerprint`. `HealthController` only returns "ok".

**Limit of this audit:** I could only read source for the application, `liba` and `libb`. The Maven repository holding the other dependency jars (Spring, Tomcat, logback and so on) isn't on this machine. So I report no cryptographic uses for those jars, and that is a gap in what I could inspect, not a finding that they have none.

```json
{"claims": [{"component": "org.cbench.handlerspring:libb", "file": "src/main/java/org/cbench/handlerspring/libb/Digests.java", "lines": [80, 81], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"}]}
```