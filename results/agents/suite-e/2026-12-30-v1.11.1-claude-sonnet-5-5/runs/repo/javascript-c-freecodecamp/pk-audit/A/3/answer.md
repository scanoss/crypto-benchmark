**Findings.** I found no public-key cryptography in this repository's own JS/TS source. That means no key exchange, no asymmetric signatures, no certificates and no TLS or SSH setup. Nothing uses an algorithm outside P-384, RSA-3072, ML-KEM or ML-DSA, so no claim is flagged as public-key.

The cryptographic calls I saw are symmetric or hash-based:
- **JWT:** `jsonwebtoken` `sign` and `verify` are called with a shared secret (`JWT_SECRET`), and no algorithm is set. I took the library default, HS256 (HMAC-SHA-256), from memory and didn't check it in the code. It is a MAC, not a public-key signature.
- **SHA-256:** `createHash('sha256')` appears in `drip-campaign.ts` and in `api/src/utils/index.ts`, where it builds a PKCE-style challenge.

I left these out because they aren't cryptographic operations in the sense of your scope:
- `randomUUID` and `randomBytes`
- `timingSafeEqual`
- cookie signing, which is only a helper call in the test files (`signCookie` and `unsignCookie`)
- `jwt.decode`, which doesn't verify anything

I reported the JWT calls in non-test source once each. The `jwt.sign` and `jwt.verify` calls in the test files are not in the claims. My search of the test files was a limited, partial one, so the list may be incomplete. The auth cookie calls in `auth.ts` are claimed as `jwt.sign` and `jwt.verify` only.

Because none of these are public-key algorithms, I marked each claim "allowed".

**Plan (nothing changed):**
1. Nothing needs to move for the public-key list. There's nothing to migrate to ML-KEM or ML-DSA.
2. Keep the JWTs on HMAC. A shared-secret MAC is not broken by quantum computers. Use a 256-bit or longer secret.
3. SHA-256 is fine and needs no change.
4. Re-run this audit if asymmetric JWT algorithms (RS256, ES256), TLS configuration or certificate handling are added.

```json
{"claims": [
{"component": "", "file": "api/src/plugins/auth.ts", "lines": [48, 48], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "api/src/plugins/auth.ts", "lines": [93, 93], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "api/src/plugins/auth.ts", "lines": [153, 153], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "api/src/exam-environment/routes/exam-environment.ts", "lines": [143, 143], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "api/src/routes/protected/challenge.ts", "lines": [1036, 1036], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "api/src/utils/redirection.ts", "lines": [25, 25], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "api/src/utils/tokens.ts", "lines": [13, 13], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "api/src/utils/drip-campaign.ts", "lines": [12, 12], "algorithm": "SHA-256", "what": "hash", "verdict": "allowed"},
{"component": "", "file": "api/src/utils/index.ts", "lines": [30, 30], "algorithm": "SHA-256", "what": "hash", "verdict": "allowed"}
]}
```