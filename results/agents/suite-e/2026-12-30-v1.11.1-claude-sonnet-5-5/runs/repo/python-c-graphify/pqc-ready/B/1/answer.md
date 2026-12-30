No use of quantum-vulnerable public-key cryptography appears in the inventory, so there is nothing to migrate on that front.

The scanner found 58 uses, all in the project's own code. None is a public-key primitive:
- **Hashes:** 56 uses, made up of SHA-256 (25), SHA-1 (22), MD5 (8) and BLAKE2b (1). These are not broken by Shor's algorithm. SHA-1 and MD5 are weak classically and should be replaced anyway.
- **Stream cipher:** one RC4 use. It is symmetric and also weak classically.
- **Random generator:** one CSPRNG use.

I did not open the individual findings. The conclusion rests on the scanner's counts, which list no RSA, ECDSA, ECDH, DH, DSA, Ed25519 or X25519. A public-key use the scanner missed would not show up here.

```json
{"claims": []}
```