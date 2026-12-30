I found no key exchange in this repository. Its only public-key uses are one signature verification and two certificate operations. In none of them does the code fix the algorithm, so I flagged all three. The scanner's other four findings are hashes (MD5 ×2, SHA-1, SHA-256). They aren't public-key algorithms, so I left them out of the claims.

**Findings**
- **Signature:** `ApkSignatureNode.java:176` calls `ApkVerifier.verify()` from apksig. The signature scheme comes from the APK being inspected. APKs are commonly signed with RSA, ECDSA or DSA. I can't show it's only P-384, RSA-3072, ML-KEM or ML-DSA, so I flagged it.
- **Certificate parsing:** `CertificateManager.java:42` calls `CertificateFactory.generateCertificates`. It accepts any certificate type, and the scanner marks it unreachable. I flagged it.
- **Certificate encoding:** `CertificateManager.java:159` calls `cert.getEncoded()`. The key algorithm depends on the certificate being read, so I flagged it.

**Plan (nothing changed yet)**
1. Confirm what the project needs. Jadx only reads and inspects third-party APK signatures and certificates. It doesn't create keys or sign anything itself. The algorithms in those inputs are outside our control.
2. Add a report, such as a log line or UI warning. It would show each inspected certificate's public-key algorithm and size, and flag anything that isn't P-384, RSA-3072, ML-KEM or ML-DSA. It could be built from `X509Certificate.getPublicKey()` and `getSigAlgName()`.
3. Check whether apksig and the JDK can parse ML-DSA certificates. If they can't, plan a library upgrade.
4. Weak fingerprint hashes (MD5, SHA-1) in `CertificateManager` are a separate hygiene issue. I'd keep them only as display fingerprints, alongside SHA-256.
5. Add tests with RSA-2048, P-256 and RSA-3072 certificates, so the flagging logic has known cases.

```json
{"claims": [
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/treemodel/ApkSignatureNode.java", "lines": [176, 176], "algorithm": "unknown", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [42, 42], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [159, 159], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"}
]}
```