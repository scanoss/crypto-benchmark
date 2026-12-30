The repository has no active public-key cryptography that a quantum computer breaks. It only reads and displays certificates. The inventory scanner found six cryptographic uses, and I read `CertificateManager.java` to check them.

**Quantum-vulnerable uses (public-key):**
- `jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java`, line 42: `CertificateFactory.generateCertificates` parses X.509 certificates, typically from an APK signature. The certificates can carry RSA, DSA or EC keys and signatures, which a quantum computer breaks. The code only parses them. It never verifies a signature or generates a key, and the scanner marks this call unreachable.
- Lines 93–123 of the same file read the RSA and DSA public key parameters (`getPublicKey`, `getModulus`, `getY`) and print them. This is display only, with no key operation. The scanner did not list these calls, so I did not add them as claims.

The repository does not sign, verify, encrypt, generate keys, agree keys or open TLS or SSH sessions with RSA, ECDSA, DH or similar.

**Not quantum-vulnerable by this test (hashes):**
- `FileUtils.java`, line 498, uses MD5 to hash plugin options.
- `CertificateManager.java`, line 158, computes MD5, SHA-1 and SHA-256 certificate fingerprints. Line 159 (`getEncoded`) only serializes the certificate before hashing.
- MD5 and SHA-1 are weak for classical reasons, and a quantum computer does not break them in the way it breaks RSA. They are worth replacing, but they are not a post-quantum problem. I did not claim them.

**Readiness:** The project does not use public-key cryptography of its own, so it has no migration work. Its one exposure is that it parses and displays certificates, which carry RSA and DSA keys. It will keep working when certificates move to post-quantum algorithms. It may show an empty public-key section for key types it does not recognize, because `generatePublicKey` only handles RSA and DSA.

```json
{"claims": [{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [42, 42], "algorithm": "unknown", "what": "certificate", "verdict": ""}]}
```