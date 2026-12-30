I found no use of public-key cryptography that a quantum computer breaks, so nothing in the inventory needs migrating. This rests on the scanner's inventory of 54 findings in 17 project files. I did not open the source files myself.

- **JWT verification:** The 12 signature findings are all `jsonwebtoken` `jwt.verify` calls. Each one passes a shared string secret (`JWT_SECRET`, `'wrong-secret'`, or `secret`). That makes them symmetric HMAC checks, not RSA or ECDSA. The calls are in `auth.ts`, `challenge.ts`, `exam-environment.ts`, `redirection.ts` and the tests. I inferred HMAC from the secret argument. The scanner did not label the algorithm.
- **JWT decoding:** The 9 `jwt.decode` calls only parse a token. They perform no signature or key operation.
- **Other primitives:** The rest of the inventory is HMAC-SHA-256 (24 findings), CSPRNG (6), SHA-256 (2) and MD5 (1). Symmetric primitives, hashes and random generators are not broken by Shor's algorithm. MD5 is weak for classical reasons, but that is not a quantum issue.
- **What is missing:** The inventory has no RSA, ECDSA, Ed25519, DH or ECDH use, no key generation, no certificate handling and no TLS or SSH context.

**Caveats:**
- The inventory only covers calls in the project's own code. TLS is probably terminated outside it (for example by a load balancer or the database driver), and it would not appear here. Check that layer separately.
- If a JWT is ever switched to an asymmetric algorithm such as RS256 or ES256, those `verify` calls would become quantum-vulnerable.

```json
{"claims": []}
```