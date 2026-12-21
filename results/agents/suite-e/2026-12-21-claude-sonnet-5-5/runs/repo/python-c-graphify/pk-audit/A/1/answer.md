I found no public-key cryptography in this repository: no key exchange, no signatures and no certificates. So nothing is flagged, and I made no changes.

**What I searched for.** I looked through the project's own `.py` files, tests included, for `hashlib`, `hmac`, `ssl`, `cryptography`, `Crypto`, `paramiko`, `jwt`, `nacl` and `secrets`. I also searched for md5/sha1/sha256/blake2 calls and for TLS context creation.

**What I found.**
- **Hashing only:** the only cryptographic calls are `hashlib` digests, mainly SHA-1, SHA-256 and MD5, plus one `blake2b` in `graphify/extract.py`. They are used for cache keys, node IDs and fingerprints, for example `graphify/cache.py:78`, `graphify/ids.py:90` and `graphify/watch.py:1986`. Several already pass `usedforsecurity=False`.
- **HTTP Digest auth sample:** `worked/httpx/raw/auth.py:85-91` uses MD5 for HTTP Digest authentication, as protocol-mandated sample code.
- **Not a MAC computation:** `graphify/serve.py:3574` calls `hmac.compare_digest`, which only compares two values in constant time.
- **No TLS or SSH:** no `ssl` contexts, TLS sessions or SSH sessions are opened anywhere.

**Verdicts.** Hashes are not public-key algorithms, so they fall outside your P-384 / RSA-3072 / ML-KEM / ML-DSA rule. I left them out of the claims rather than label them "allowed" or "flagged". If you want them listed anyway, the SHA-1/MD5 uses are the ones to watch, though they are non-security identifiers here.

**Plan, since you asked for one before any change.** No migration work is needed for public-key algorithms. If you want hash hygiene, the optional steps are:
1. Add `usedforsecurity=False` to the SHA-1 and MD5 calls that lack it.
2. Leave `worked/httpx/raw/auth.py` alone, because it is sample code and MD5 is fixed by the Digest protocol.
3. Add a lint check that fails the build if `rsa`, `ec`, `dsa`, `ssl` or `cryptography` imports appear without review.

```json
{"claims": []}
```