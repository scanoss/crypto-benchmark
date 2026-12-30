The only cryptographic use I found in the dependencies is in `libb`, and the application's entry point never reaches it.

- **The use:** `Digests.digest` in `libb` calls `MessageDigest.getInstance("SHA-256")` and hashes the data (`Digests.java`, lines 80–81). `liba`'s `Fingerprint.of` is the only caller (line 67).
- **Why it's unreachable:** `FingerprintController` is the only caller of `Fingerprint.of`. It has no `@RestController`, `@Controller` or `@GetMapping`. Spring never registers it, and `Main` never instantiates or calls it. `Main` only starts Spring and then requests `/fingerprint?data=hello`. `run.txt` confirms the result: that request returned 404 "Not Found", so the SHA-256 code never ran.
- **What I did not check:** The other classpath libraries (Spring, Tomcat, Jackson, logback, snakeyaml and so on) are only available as compiled jars. I did not inspect them, so I report no cryptographic uses for them.

```json
{"claims": [{"component": "org.cbench.handlerspring/libb", "file": "src/main/java/org/cbench/handlerspring/libb/Digests.java", "lines": [80, 81], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"}]}
```