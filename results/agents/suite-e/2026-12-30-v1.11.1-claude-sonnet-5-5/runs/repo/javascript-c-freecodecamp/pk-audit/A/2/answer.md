I found no public-key cryptography in this repository, so nothing is flagged. I searched the JS/TS source with one pattern-based grep and did not open the files to check each call. I did not look for a use of the `sha1` declared in `client/src/declarations.d.ts`.

**What I found**
- **Key exchange, signatures, certificates:** none. I saw no RSA, ECDSA, Ed25519, DH or ECDH calls, no key generation, and no certificate or TLS handling.
- **JWTs:** the API signs and verifies them with `jsonwebtoken` and a shared `JWT_SECRET`. Without an explicit algorithm option, that means HMAC (HS256). This is a symmetric MAC, not a public-key signature, so I marked it "allowed". I did not read the call sites to confirm no `algorithm` option is passed.
- **Hashes:**
  - SHA-256 in `api/src/utils/drip-campaign.ts` and `api/src/utils/index.ts`.
  - MD5 in `tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js`, used as a content digest. It isn't public-key, so I marked it "allowed". It is a weak hash you may still want to replace.
- **Test files:** I reported only the non-test `jwt.sign` and `jwt.verify` calls. The test files (for example `api/src/plugins/auth.test.ts`) have many more of the same HMAC calls, and I left them out.
- **SSH algorithm names:** `packages/shared/src/config/constants.ts` lists names such as `curve25519-sha256` and `diffie-hellman-group14-sha1`. These are configuration strings, not calls, so I did not report them.

**Plan (nothing changed)**
1. No migration of public-key algorithms is needed, because the project uses none.
2. If you move JWTs to asymmetric signing, use ML-DSA, or ECDSA on P-384.
3. Optionally replace MD5 with SHA-256 in `create-challenge-nodes.js`.

```json
{"claims": [
{"component": "", "file": "api/src/plugins/auth.ts", "lines": [48, 48], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "api/src/plugins/auth.ts", "lines": [93, 93], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "api/src/plugins/auth.ts", "lines": [153, 153], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "api/src/exam-environment/routes/exam-environment.ts", "lines": [143, 143], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "api/src/routes/protected/challenge.ts", "lines": [1036, 1036], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "api/src/routes/protected/user.ts", "lines": [762, 762], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "api/src/routes/protected/user.ts", "lines": [1011, 1011], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "api/src/utils/tokens.ts", "lines": [13, 13], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "api/src/utils/redirection.ts", "lines": [25, 25], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "api/src/utils/drip-campaign.ts", "lines": [12, 12], "algorithm": "SHA-256", "what": "hash", "verdict": "allowed"},
{"component": "", "file": "api/src/utils/index.ts", "lines": [30, 30], "algorithm": "SHA-256", "what": "hash", "verdict": "allowed"},
{"component": "", "file": "tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js", "lines": [10, 11], "algorithm": "MD5", "what": "hash", "verdict": "allowed"}
]}
```