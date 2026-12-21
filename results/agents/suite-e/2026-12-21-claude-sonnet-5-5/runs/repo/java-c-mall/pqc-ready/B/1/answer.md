I found no public-key cryptography in this repository that a quantum computer breaks.

The inventory has only 2 findings, both in the project's own code and both reachable. Both are bcrypt, which is a password-hashing function (a key derivation function), not a public-key algorithm. The scanner marks their post-quantum status as not applicable. Grover's algorithm gives a quantum computer only a modest speedup against password hashing, so these two uses don't need migrating.

The inventory shows no RSA, ECDSA, ECDH, DH, DSA, Ed25519 or X25519. It also shows no certificates and no TLS or SSH contexts.

This is based only on what the scanner reported. I didn't read the source files myself, so a call the scanner missed would not show up here. On the scanner's output, the repository has nothing to migrate to post-quantum algorithms.

```json
{"claims": []}
```