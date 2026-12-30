The repository has no public-key cryptography that a quantum computer breaks. I found nothing to migrate.

The scanner inventory has 57 findings, all in the project's own code. None is public-key cryptography:
- **Hashes (56):** SHA-256 (25), SHA-1 (22), MD5 (8) and BLAKE2b (1).
- **Random generator (1):** a CSPRNG.

I also searched the `.py` files for imports of `cryptography`, `Crypto`, `nacl`, `paramiko`, `rsa`, `ecdsa`, `jwt`, `ssl` and `OpenSSL`. There were no matches. So I found no RSA, ECDSA, Ed25519, DH, ECDH or X25519, and no TLS or SSH sessions.

Hashes and a CSPRNG are not broken by Shor's algorithm. A quantum computer only weakens them modestly, through Grover's algorithm. Two things are worth knowing, though they aren't quantum issues:
- MD5 and SHA-1 are already weak against classical collision attacks. If they are used for integrity or security rather than for cache keys or IDs, move them to SHA-256. I did not check what each one is used for.
- The 56 hash findings were all marked "not applicable" for post-quantum status, and the CSPRNG was marked "unassessed". I did not look at the CSPRNG call separately.

```json
{"claims": []}
```