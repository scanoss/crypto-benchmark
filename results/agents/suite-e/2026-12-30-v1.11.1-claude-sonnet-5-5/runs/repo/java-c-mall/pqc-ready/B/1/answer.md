The inventory shows no public-key cryptography that a quantum computer breaks, so I'm reporting nothing.

The scanner found 4 cryptographic uses in the project's own code, across 3 files. All four are reachable, and none is public-key:
- Two are HMAC or HMAC-SHA256 (message authentication).
- Two are bcrypt (password hashing).

I found no RSA, ECDSA, ECDH, DH, DSA or Ed25519, and no TLS, SSH or certificate handling. HMAC and bcrypt are symmetric or hash-based, and the scanner marks all four as not applicable for post-quantum status. A quantum computer running Shor's algorithm doesn't break them in the way it breaks public-key schemes.

On this inventory, the repository has nothing that needs migrating to post-quantum algorithms. This covers only what the scanner detected. I didn't read the source files myself.

```json
{"claims": []}
```