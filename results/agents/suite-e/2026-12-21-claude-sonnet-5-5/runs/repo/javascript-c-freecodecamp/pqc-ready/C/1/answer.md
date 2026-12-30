Mostly noise. No asymmetric use found.

**Result:** I found no public-key cryptography that a quantum computer breaks in this repository's JavaScript/TypeScript source.

- The scanner reports 54 findings. None is RSA, ECDSA, ECDH, DH, DSA or Ed25519.
- The 12 "signature" findings are all `jsonwebtoken.verify(token, JWT_SECRET)` calls, for example in `api/src/plugins/auth.ts` and `api/src/utils/redirection.ts`. These use a shared secret, so they are HMAC (HS256), which is symmetric. Grover's algorithm only halves the effective strength of a symmetric key, so a 256-bit key stays adequate. I did not open the sign calls to confirm the algorithm, so HS256 is inferred from the shared-secret usage.
- The other findings are HMAC-SHA-256, SHA-256, one MD5, CSPRNG calls and `jwt.decode`, which does no verification. None of these is broken by Shor's algorithm.
- I also searched the code for key-pair generation, sign/verify objects, RSA, ECDH/DH, WebCrypto and named curves. It turned up only unrelated word matches.

The repository has nothing that needs a post-quantum replacement. Separately, the MD5 use is a classical weakness, not a quantum one. TLS is presumably terminated outside this code, so I can't assess it here.

```json
{"claims": []}
```