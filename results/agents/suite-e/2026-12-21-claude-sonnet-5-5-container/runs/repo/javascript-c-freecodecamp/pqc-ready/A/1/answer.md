No use of public-key cryptography that a quantum computer breaks turned up in this repository's own JavaScript and TypeScript code. I found nothing to migrate. That rests on one pattern search, so a quantum-breakable use that none of my search terms matched would not show up.

- **JWTs:** Every JWT call (`jwt.sign`, `jwt.verify`, `jwt.decode`) in `api/src` passes a shared string, `JWT_SECRET`. None names an algorithm or uses a key pair, so these are symmetric HMAC tokens (the `jsonwebtoken` default, HS256). Grover's algorithm only halves the effective strength of HMAC, so it is not a quantum-broken use. A 256-bit secret is enough.
- **Other matches:** The remaining hits for "RSA" or "ssh" are not cryptographic calls. One is a forum link constant in `client/src/templates/Challenges/components/help-modal.tsx`. The other is a list of reserved names in `packages/shared/src/config/constants.ts`.
- **What I did not find:** I found no RSA, ECDSA, Ed25519, X25519, ECDH or DH key generation, signing or key agreement. I also found no use of `node:crypto`, WebCrypto, `node-forge`, `elliptic` or `tweetnacl`. I did not search for direct TLS or SSH calls beyond the `tls.`, `https.` and `ssh` patterns.

So the project has no public-key exposure of its own. Any quantum exposure would come from TLS and certificates handled by the hosting platform and by dependencies, which are outside this scope.

```json
{"claims": []}
```