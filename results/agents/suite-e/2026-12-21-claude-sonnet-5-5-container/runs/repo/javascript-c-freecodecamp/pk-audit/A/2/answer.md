I found no public-key cryptography in this repository, so there is nothing to flag and the claims list is empty. I searched the project's own JS/TS source with pattern searches. I did not open the files and read them.

**What I found**
- **Key exchange:** no uses (no ECDH, DH or X25519).
- **Signatures and certificates:** no RSA, ECDSA, Ed25519, ML-DSA, X.509 or TLS-context calls.
- **JWTs:** `jsonwebtoken` calls `jwt.sign` and `jwt.verify` are made with a shared secret (`JWT_SECRET`). That is HMAC, a symmetric MAC, so it is not a public-key algorithm. These calls are in `api/src/plugins/auth.ts`, `api/src/routes/protected/user.ts`, `api/src/routes/protected/challenge.ts` and `api/src/exam-environment/routes/exam-environment.ts`, plus their tests. I did not check whether an algorithm is set explicitly, so HS256 is only the library default.
- **Hashes:** SHA-256 in `api/src/utils/drip-campaign.ts:12` and `api/src/utils/index.ts:30`, and MD5 in `tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js:11`. These are not public-key and outside the inventory you asked for. MD5 is weak for integrity, but it is not a post-quantum migration issue.
- **SSH strings:** `'ssh'` and `'ssh-rsa'` in `packages/shared/src/config/constants.ts:573-574` are constants in a list, not calls, so they are not uses.

**Plan (nothing changed)**
1. No public-key migration is needed.
2. Optionally, keep the JWT secret long and random, and review the MD5 use if it matters for integrity.
3. Re-run this audit if asymmetric JWTs, TLS or SSH are added.

```json
{"claims": []}
```