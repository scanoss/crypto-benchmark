I found no public-key cryptography in this repository's JavaScript or TypeScript source. That means no key exchange, no certificates, and no RSA, ECDSA, Ed25519, DH or other public-key algorithm to flag.

**Inventory**
- **Signatures:** The API signs and verifies JWTs with `jsonwebtoken` and a shared secret (`JWT_SECRET`). No algorithm is named, so the library default (HS256, HMAC-SHA256) applies. This is symmetric, so it is not a public-key algorithm and I marked it "allowed". I did not open `jsonwebtoken` or the secret's definition to confirm that default.
  - `api/src/plugins/auth.ts` lines 48, 93 and 153 are the calls. Lines 98 and 164 are `jwt.decode`, which does not verify anything.
  - `api/src/exam-environment/routes/exam-environment.ts` line 143 is a `jwt.verify` call.
  - The test files also call `jwt.sign` and `jwt.verify`. I left them out of the claims.
- **Hashes:** The hashes are not key exchange, signatures or certificates, so I left them out of the claims. They are SHA-256 in `api/src/utils/drip-campaign.ts` and `api/src/utils/index.ts`, and MD5 in `tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js`. The MD5 use is weak. It is not a public-key issue, but it is worth replacing with SHA-256.
- **Key exchange and certificates:** No uses found. I searched for `generateKeyPair`, `createSign`, `createECDH`, `createDiffieHellman`, `publicEncrypt`, `subtle`, TLS contexts and PEM blocks.
- **Search limit:** The first search was capped at 80 results. A second, narrower search covered crypto imports and hash, HMAC, signing and TLS calls. I did not open every file, so a use that matches neither search could be missed.

**Plan (nothing has been changed)**
1. Leave the HS256 JWTs as they are. They are symmetric, so quantum computers threaten them far less than public-key schemes. If you later want asymmetric tokens, use ML-DSA, not RS256 or ES256.
2. Optionally replace the MD5 use with SHA-256.
3. Re-audit if TLS, SSH or certificate handling lives outside this JavaScript and TypeScript code, for example in infrastructure configuration.

```json
{"claims": [
{"component": "", "file": "api/src/plugins/auth.ts", "lines": [48, 48], "algorithm": "HMAC", "what": "signature", "verdict": "allowed"},
{"component": "", "file": "api/src/plugins/auth.ts", "lines": [93, 93], "algorithm": "HMAC", "what": "signature", "verdict": "allowed"},
{"component": "", "file": "api/src/plugins/auth.ts", "lines": [153, 153], "algorithm": "HMAC", "what": "signature", "verdict": "allowed"},
{"component": "", "file": "api/src/exam-environment/routes/exam-environment.ts", "lines": [143, 143], "algorithm": "HMAC", "what": "signature", "verdict": "allowed"}
]}
```