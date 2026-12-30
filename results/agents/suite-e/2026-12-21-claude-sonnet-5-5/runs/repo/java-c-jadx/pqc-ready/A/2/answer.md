**No, the repository is not ready for post-quantum cryptography.** I found no post-quantum algorithms. The project is jadx, a decompiler. It doesn't run its own protocols. It only reads and checks the certificates and signatures of APKs it opens. Even so, every public-key use I found relies on RSA, DSA or an unnamed classical scheme, and a quantum computer breaks all of these.

- **`jadx-gui/.../utils/CertificateManager.java:41-42`:** `CertificateFactory.getInstance` and `generateCertificates` parse X.509 certificates. These certificates carry classical public keys and signatures.
- **`jadx-gui/.../utils/CertificateManager.java:94-95, 103-104`:** the code reads RSA public keys (modulus and exponent) out of the certificate.
- **`jadx-gui/.../utils/CertificateManager.java:97-98, 116-117`:** the code reads DSA public keys out of the certificate.
- **`jadx-gui/.../treemodel/ApkSignatureNode.java:174-176`:** `ApkVerifier.Builder(...).build()` followed by `verify()` checks APK signatures (v1, v2, v3). The algorithm depends on the APK, so I list it as unknown.

I left out the MD5, SHA-1 and SHA-256 thumbprints (`CertificateManager.java:158`) and the MD5 call in `FileUtils.java:498`. Those are hashes, not public-key cryptography. Quantum computers don't break them in the same way.

```json
{"claims": [
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [41, 42], "algorithm": "unknown", "what": "certificate", "verdict": ""},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [104, 104], "algorithm": "RSA", "what": "key", "verdict": ""},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [117, 117], "algorithm": "DSA", "what": "key", "verdict": ""},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/treemodel/ApkSignatureNode.java", "lines": [174, 176], "algorithm": "unknown", "what": "signature", "verdict": ""}
]}
```