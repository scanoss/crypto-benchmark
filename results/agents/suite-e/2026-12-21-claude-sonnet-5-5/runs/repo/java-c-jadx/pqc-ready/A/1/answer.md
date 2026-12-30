The repository is not ready for post-quantum cryptography. I found four places where it uses public-key cryptography that a quantum computer breaks. All four are about reading or checking other people's APK certificates and signatures. None protects the project's own data. I did not look beyond the greps and two file reads, so a use that my search patterns missed could still exist.

- **`CertificateManager.java:41`** parses X.509 certificates with `CertificateFactory.getInstance`. The certificate's public key and signature are normally RSA, DSA or ECDSA, all of which are breakable.
- **`CertificateManager.java:93`** gets the certificate's public key and checks whether it is RSA or DSA.
- **`CertificateManager.java:104`** reads the RSA public key's modulus and exponent for display.
- **`ApkSignatureNode.java:176`** verifies the APK signature with `ApkVerifier.verify()`. APK signing schemes use RSA, ECDSA or DSA. The call doesn't name the algorithm, so I marked it as unknown.

I left out `CertificateManager.java:117`, a DSA public-key cast that I saw only in grep output and didn't read, so I can't confirm it. I also left out the hashing in `CertificateManager.java:158` (MD5, SHA-1, SHA-256 fingerprints) and `FileUtils.java:498` (MD5). Hashes aren't public-key cryptography, and a quantum computer doesn't break them in the same way.

```json
{"claims": [
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [41, 42], "algorithm": "unknown", "what": "certificate", "verdict": ""},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [93, 93], "algorithm": "unknown", "what": "key", "verdict": ""},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [104, 104], "algorithm": "RSA", "what": "key", "verdict": ""},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/treemodel/ApkSignatureNode.java", "lines": [176, 176], "algorithm": "unknown", "what": "signature", "verdict": ""}
]}
```