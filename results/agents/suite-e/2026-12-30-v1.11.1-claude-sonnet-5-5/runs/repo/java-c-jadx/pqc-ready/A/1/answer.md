The repository is not post-quantum ready, but its exposure is small. I found no key generation, signing, encryption, key agreement or TLS code. The only quantum-vulnerable public-key uses are in code that reads and checks other people's certificates and APK signatures. I searched all `.java` files for the JCA and certificate APIs. I also read `CertificateManager.java` and the verifier call in `ApkSignatureNode.java`.

Quantum-vulnerable uses:
- **Certificate parsing:** `CertificateManager.java` line 41 loads X.509 certificates, which carry RSA, DSA or EC public keys and signatures. The call is `CertificateFactory.getInstance` (line 41) followed by `generateCertificates` (line 42).
- **RSA public key reading:** lines 103–111 read the modulus and exponent of an RSA public key from the certificate. This is parsing, not a signing or encryption call. It still handles a key a quantum computer breaks, so I included it.
- **DSA public key reading:** `generateDSAPublicKey` starts at line 117. It reads a DSA public key from the certificate. I did not read that method's body. Line 117 is the only line I saw, so I used it as the span.
- **APK signature verification:** `ApkSignatureNode.java` line 176 calls `verifier.verify()` from the `ApkVerifier` library. That checks the APK's RSA, DSA or ECDSA signature. The algorithm is set by the APK being checked, so I listed it as unknown.

Not counted:
- `getThumbPrint` in `CertificateManager.java` (line 158) and `FileUtils.java` (line 498) hash data with MD5, SHA-1 or SHA-256. Hashes are not broken by Shor's algorithm. The MD5 and SHA-1 uses are weak for other reasons.
- The `getSigAlgName` reads (lines 75–76) only print a name, so they are not cryptographic operations.

```json
{"claims": [
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [41, 42], "algorithm": "unknown", "what": "certificate", "verdict": "vulnerable"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [104, 111], "algorithm": "RSA", "what": "key", "verdict": "vulnerable"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [117, 117], "algorithm": "DSA", "what": "key", "verdict": "vulnerable"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/treemodel/ApkSignatureNode.java", "lines": [176, 176], "algorithm": "unknown", "what": "signature", "verdict": "vulnerable"}
]}
```