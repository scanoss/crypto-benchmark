The scan found no public-key cryptography that a quantum computer breaks. The inventory has 50 findings across 19 files, all in the project's own code and all reachable. None of them is RSA, ECDSA, Ed25519, DH, ECDH, X25519 or DSA. I didn't read the source files themselves, only the scanner's output.

What the scanner found:
- **JWT signing and verifying (`jsonwebtoken`)**: this is the bulk of the findings, in `api/src/plugins/auth.ts`, `api/src/utils/tokens.ts`, `api/src/routes/protected/user.ts` and several test files. Every call uses a shared string secret (`JWT_SECRET` or a test secret), so it is symmetric HMAC-SHA-256. The scanner labels some of the `jwt.verify` calls as "signature" with no algorithm, but they take the same shared secret, so they are not public-key signatures. Quantum computers don't break HMAC in a practical way.
- **Cookie signing (`@fastify/cookie`)**: HMAC-SHA-256 with a shared secret, in `api/src/plugins/cookies.ts`.
- **Hashing**: SHA-256 in `api/src/utils/index.ts` and `api/src/utils/drip-campaign.ts`, and MD5 in `tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js` (line 10). MD5 is already weak, but that is a classical problem and not a quantum one. It is used for a content digest.
- **Random numbers**: `randomUUID`, `randomBytes` and `getRandomValues`. These are not public-key cryptography.
- **TLS, SSH, certificates and key exchange**: none detected.

So there is nothing in the scanned code to migrate to post-quantum algorithms. Two caveats:
- The scanner only sees calls in JS/TS source. TLS terminated outside the code, such as at a load balancer, or the Auth0 login flow, would not show up here. Auth0 is third-party and uses public-key cryptography. I can't confirm from this data whether the JWTs the code handles are Auth0's.
- The MD5 digest could be moved to SHA-256 as ordinary hygiene.

```json
{"claims": []}
```