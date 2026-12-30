I found no public-key cryptography in this repository that a quantum computer breaks.

The inventory has only two findings. Both are bcrypt, a password-hashing function (KDF) that is reachable from the application. Both are marked as not applicable to post-quantum concerns. The inventory shows no RSA, ECDSA, ECDH, DH, DSA, Ed25519 or X25519 use, and no TLS or certificate handling.

Bcrypt is not broken by Shor's algorithm, so nothing needs migrating. This rests on the scanner's inventory alone. I did not read the source files myself, so anything the scanner did not detect is not covered.

```json
{"claims": []}
```