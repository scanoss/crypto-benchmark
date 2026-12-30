The inventory shows no use of public-key cryptography that a quantum computer breaks. I found no RSA, ECDSA, Ed25519, DH, ECDH, DSA or X25519 calls, and no certificate, TLS or SSH handling.

The scanner found 57 uses in the project's own Python files. All are symmetric or hash primitives:

- **Hashes:** SHA-256 (25), SHA-1 (22), MD5 (8) and BLAKE2b (1). They are used for cache keys, IDs, salts and file fingerprints. A quantum computer does not break these the way it breaks public-key schemes. Grover's algorithm only halves their effective strength, and SHA-256 stays adequate.
- **Random numbers:** one `os.urandom` call, in a test (`tests/test_office_limits.py`, line 77). It is not public-key cryptography.

The inventory lists 56 of these uses as "not applicable" for post-quantum status and the `os.urandom` call as "unassessed".

**Caveats:**
- MD5 and SHA-1 are weak against classical attacks, though that is a separate problem from post-quantum migration. The code mostly passes `usedforsecurity=False` or uses them for non-security IDs. The one exception is the digest-auth code in `worked/httpx/raw/auth.py` (lines 85–91), which is unreachable.
- The inventory covers only the call sites the scanner detected. Dependencies and non-Python files are out of scope. I didn't check whether the code relies on libraries for TLS or signatures, such as HTTPS clients for LLM calls. Those would be the dependency's own crypto, not calls in this code.

The repository is ready as far as its own code goes: there is nothing public-key to migrate. The claims list is empty.

```json
{"claims": []}
```