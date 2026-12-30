I found no public-key cryptography that a quantum computer breaks in this repository. The only unrelated hit was `RSA` as a forum-link constant in `help-modal.tsx`, which isn't a cryptographic call.

- **Signatures:** The inventory reports 9 signature findings. All are `jwt.verify(token, JWT_SECRET)` calls from `jsonwebtoken`, in `api/src/exam-environment/routes/exam-environment.ts`, `api/src/plugins/auth.ts`, `api/src/routes/protected/challenge.ts`, `api/src/utils/redirection.ts` and some test files. The call passes a shared secret rather than a public key. That makes these HMAC (symmetric) tokens, so Shor's algorithm doesn't break them. I inferred the HMAC part from the shared secret in the call. I didn't open the signing calls to confirm the algorithm.
- **Other findings:** The remaining 41 are HMAC-SHA-256, plain hashes (one MD5, two SHA-256) and random-number generation. None of these is public-key cryptography. MD5 is weak, but that is a separate problem from quantum attacks.
- **Key exchange, public-key encryption, and RSA/ECC key generation or certificates:** I found none. A regex search of the JS/TS sources for key-generation, ECDH/DH, RSA/ECDSA/EdDSA and X25519 calls found nothing.

So there is nothing to migrate to post-quantum algorithms today, based on the source code. TLS and SSH are probably handled outside this code, such as by the host, a proxy or the database driver. I can't see that from the source, and it is where quantum-vulnerable exchanges would appear.

```json
{"claims": []}
```