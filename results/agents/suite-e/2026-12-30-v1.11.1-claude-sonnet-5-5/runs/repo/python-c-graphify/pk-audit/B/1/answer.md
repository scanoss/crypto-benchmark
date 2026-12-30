The inventory has no key exchange, signature or certificate uses, so I found nothing to flag as a non-allowed public-key algorithm.

The scanner reported 58 findings across 34 project files. By type they are:
- **Hashes (56):** MD5 (8), SHA-1 (22), SHA-256 (25) and BLAKE2b (1). The counts add up to 56 only if one finding carries two algorithm labels.
- **Stream cipher (1):** RC4.
- **Random number generator (1):** a CSPRNG.

There are no findings for RSA, ECDSA, Ed25519, DH, ECDH, KEMs, certificates or protocols. Hashes, RC4 and the CSPRNG are outside the scope of the P-384 / RSA-3072 / ML-KEM / ML-DSA rule, so I made no claims for them. I did not open individual findings, and the answer rests on the summary counts alone.

**Plan (nothing changed):**
1. Confirm that the project really has no public-key usage. The scanner may miss calls that go through wrappers or dynamic imports, so I would grep the source by hand.
2. Separately from this rule, replace MD5 and SHA-1 where they are used for security purposes, and remove RC4. These are classical weaknesses, not post-quantum issues.
3. If public-key crypto is added later, restrict it to P-384, RSA-3072, ML-KEM or ML-DSA.

```json
{"claims": []}
```