The grep was too noisy to settle this, but the scanner inventory already answers it: all 58 findings are symmetric or hash primitives, and none is key exchange, a signature or a certificate.

**Inventory**
- Key exchange: none found.
- Signatures: none found.
- Certificates: none found.
- Public-key algorithms: none found, so nothing is flagged under the P-384, RSA-3072, ML-KEM and ML-DSA policy.
- What the scanner did find (non-public-key, so outside the policy):
  - MD5: 8 findings.
  - SHA-1: 22 findings.
  - SHA-256: 25 findings.
  - BLAKE2b: 1 finding.
  - RC4: 1 finding.
  - CSPRNG: 1 finding.
- The only RSA, DSA, ECDSA and Ed25519 text in the source is a filename regex in `graphify/detect.py:146`. It matches `id_rsa`-style private-key files so they can be skipped. It does not perform any cryptographic operation, so I did not report it as a use.

**Plan** (nothing has been changed)
1. No public-key migration is needed, because the project has no public-key use.
2. Optionally, review the MD5, SHA-1 and RC4 uses to see whether they are security-relevant or only used for fingerprinting or caching. This is outside the stated policy. I did not open those call sites, so I can't say which they are.
3. Add a check that fails if public-key code is introduced later.

As the question asked about public-key uses only, I made no claims for the hash, RC4 and CSPRNG findings.

```json
{"claims": []}
```