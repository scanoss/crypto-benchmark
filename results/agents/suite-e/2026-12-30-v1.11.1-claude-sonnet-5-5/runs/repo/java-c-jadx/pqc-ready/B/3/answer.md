The repository doesn't show any post-quantum readiness. The scanner found no post-quantum algorithms. It found three places that use public-key cryptography, and a quantum computer breaks all three. The scanner reported 7 findings in total, all in the project's own code. The other four are hashes, which aren't public-key cryptography.

**Public-key uses a quantum computer breaks**
- `jadx-gui/src/main/java/jadx/gui/treemodel/ApkSignatureNode.java:176` calls `ApkVerifier.verify()` from apksig. It verifies the signatures on an APK. APK signatures use RSA, ECDSA or DSA, which Shor's algorithm breaks. The call doesn't fix which one, so I've recorded the algorithm as "unknown". The scanner marks it reachable.
- `jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java:42` parses X.509 certificates with `CertificateFactory.generateCertificates`. The certificates carry public keys and signatures that are vulnerable. The call doesn't fix the algorithm. The scanner marks it unreachable.
- `jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java:159` calls `cert.getEncoded()`, which serializes a certificate. It is reachable. It only reads a certificate and doesn't perform a public-key operation itself. I've included it because it handles certificate public-key material.

**Not counted**
- The MD5, SHA-1 and SHA-256 hashes at `FileUtils.java:498` and `CertificateManager.java:158` are not public-key cryptography. MD5 and SHA-1 are weak for other reasons. SHA-256 is not broken by quantum computers in a way that needs migration. They are used for input hashing and certificate fingerprints.

**What to migrate:** The work is limited to APK signature verification and certificate handling. Both depend on the Android APK signing ecosystem and on what apksig supports, so the project can't change them on its own.

```json
{"claims": [
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/treemodel/ApkSignatureNode.java", "lines": [176, 176], "algorithm": "unknown", "what": "signature", "verdict": ""},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [42, 42], "algorithm": "unknown", "what": "certificate", "verdict": ""},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [159, 159], "algorithm": "unknown", "what": "certificate", "verdict": ""}
]}
```