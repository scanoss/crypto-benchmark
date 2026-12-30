I found no use of quantum-vulnerable public-key cryptography in this repository's own JavaScript or TypeScript code. That doesn't make it post-quantum ready, because it also uses no post-quantum algorithms. It simply has no public-key cryptography to migrate. I searched the source with pattern matching and did not read every file in full.

- **JWTs:** the code calls `jsonwebtoken` `sign`, `verify` and `decode` in `api/src/plugins/auth.ts`, `api/src/utils/tokens.ts` and other files. Every call uses a shared secret (`JWT_SECRET`). I saw no RS, ES or PS algorithm selected and no key pair. These are therefore symmetric HMAC (HS256) tokens, which a quantum computer does not break.
- **Hashing:** SHA-256 appears in `api/src/utils/drip-campaign.ts:12` and `api/src/utils/index.ts:30`. A quantum computer does not break SHA-256 either.
- **Other crypto calls:** `timingSafeEqual` and `randomUUID` are not public-key operations.
- **Public-key APIs:** I found no calls to any of the following:
  - `generateKeyPair`
  - `createSign` or `createVerify`
  - `publicEncrypt`
  - `createECDH` or `createDiffieHellman`
  - `subtle` (WebCrypto)
  - forge, jsrsasign, elliptic, openpgp or ssh2
- **TLS:** I saw no TLS or SSH contexts opened in the project code. TLS is probably terminated outside the application, but I did not verify that.

```json
{"claims": []}
```