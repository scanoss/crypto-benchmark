The inventory doesn't show a clear quantum-vulnerable use of public-key cryptography in this repository's own code. It does show two certificate calls whose key algorithm the code doesn't fix. I can't call the repository "ready" from this alone, because the scanner only lists calls it detects.

**Certificate handling (algorithm unknown, probably RSA or ECDSA in practice):**
- `jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java:42` parses certificates with `CertificateFactory.generateCertificates`. The scanner marks it unreachable. The certificates it reads are APK signing certificates, which usually carry RSA, DSA or EC keys, and a quantum computer breaks all three. The call itself doesn't fix the algorithm.
- `jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java:159` serializes a certificate with `cert.getEncoded()`. It is reachable, through `ApkSignatureNode.writeCertificate` and the fingerprint code. This only encodes the certificate, and it performs no signing or key agreement.

**Not affected:**
- The remaining findings are hashes: MD5 in `FileUtils.java:498`, and MD5, SHA-1 and SHA-256 in `CertificateManager.java:158`. These are not public-key operations, so Shor's algorithm doesn't break them. MD5 and SHA-1 are weak for other reasons.
- The inventory shows no use of key generation, signing, verification, key exchange, public-key encryption or TLS/SSH in the project's own code.

**What this means for migration:** jadx only reads and displays signing certificates of the APKs it decompiles. It doesn't use public-key cryptography to protect its own data or traffic. There is little to migrate in the project's own code. If the APK signature verification lives in a dependency, it is outside this scope.

```json
{"claims": [
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [42, 42], "algorithm": "unknown", "what": "certificate", "verdict": ""},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [159, 159], "algorithm": "unknown", "what": "certificate", "verdict": ""}
]}
```