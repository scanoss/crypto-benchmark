The repository is not ready for post-quantum cryptography, but it has little exposure. The inventory shows no project code that generates keys, signs, encrypts or agrees keys with RSA, ECDSA, DH or similar. All it does is verify APK signatures and handle X.509 certificates, and both depend on public-key algorithms that a quantum computer breaks. I took these findings from the inventory scan and did not open the source files.

- **APK signature verification:** `jadx-gui/src/main/java/jadx/gui/treemodel/ApkSignatureNode.java:176` calls `ApkVerifier.verify()` from the apksig library. The algorithm depends on how each APK was signed, typically RSA, ECDSA or DSA, so I list it as "unknown".
- **Certificate parsing:** `jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java:42` calls `CertificateFactory.generateCertificates`. The scanner marks this call unreachable.
- **Certificate serialization:** `CertificateManager.java:159` calls `cert.getEncoded()`, which DER-encodes a certificate that carries a public key. This only encodes the certificate and does not itself sign or verify anything.

The MD5, SHA-1 and SHA-256 hash calls (`FileUtils.java:498` and `CertificateManager.java:158`) are not broken by a quantum computer in the way public-key algorithms are. MD5 and SHA-1 are weak for other reasons, so I left them out.

```json
{"claims": [
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/treemodel/ApkSignatureNode.java", "lines": [176, 176], "algorithm": "unknown", "what": "signature", "verdict": ""},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [42, 42], "algorithm": "unknown", "what": "certificate", "verdict": ""},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [159, 159], "algorithm": "unknown", "what": "certificate", "verdict": ""}
]}
```