I found no key exchange in the project. I found one signature verification and three certificate uses. None of them fixes its public-key algorithm in code, so I flagged all four. I made no changes.

**Signatures**
- `ApkSignatureNode.java:176` calls `ApkVerifier.verify()`. The APK's own signature scheme decides the algorithm. That is usually RSA, ECDSA or DSA, and it is not necessarily RSA-3072 or P-384. I flagged it because the code doesn't limit it to an allowed algorithm.

**Certificates**
- `CertificateManager.java:42` parses certificates with `CertificateFactory.generateCertificates`. The scanner marked it unreachable. The key type is whatever the input certificate carries, so I flagged it.
- `CertificateManager.java:159` calls `cert.getEncoded()` to serialize a certificate. It is reachable, and the key type again comes from the input, so I flagged it.
- `CertificateManager.java:158` (MD5, SHA-1 and SHA-256, chosen by the `type` argument) and `FileUtils.java:498` (MD5) are hashes, not public-key algorithms. I left them out of the claims. MD5 and SHA-1 are weak on classical grounds, but that is a separate issue from the post-quantum migration.

**Plan (nothing executed yet)**
1. Confirm which key types the certificates and APK signatures in `ApkSignatureNode` and `CertificateManager` can carry. jadx only inspects third-party APKs, so it can't choose their algorithms.
2. Treat these as read-only analysis of input. Don't swap algorithms. Instead, report the key algorithm (RSA, EC or DSA) and key size in the GUI. Mark anything that isn't P-384, RSA-3072, ML-DSA or ML-KEM.
3. Check that the `apksig` library version supports newer signing schemes. Add ML-DSA verification when `apksig` supports it.
4. Optionally replace MD5 and SHA-1 fingerprints with SHA-256 as the default.
5. Add tests that cover RSA, EC and DSA certificates.

```json
{"claims": [
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/treemodel/ApkSignatureNode.java", "lines": [176, 176], "algorithm": "unknown", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [42, 42], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [159, 159], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"}
]}
```