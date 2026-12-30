I found no key exchange in the project. It has one signature verification and two certificate uses, and I flagged all three. Nothing was changed.

**Inventory** (scanner results; I didn't open the source files)
- **Signatures:** `ApkSignatureNode.java:176` calls `ApkVerifier.verify()` from apksig. It verifies the signature on an APK. The key algorithm depends on the APK being checked (RSA, ECDSA or DSA), so the call doesn't fix one.
- **Certificates:**
  - `CertificateManager.java:42` parses certificates with `CertificateFactory.generateCertificates`. The scanner marks it unreachable.
  - `CertificateManager.java:159` calls `cert.getEncoded()` to get the DER form for fingerprinting. It is reachable.
  - The key type inside these certificates is not set by the code.
- **Hashes:** MD5, SHA-1 and SHA-256 are used for file and certificate fingerprints (`FileUtils.java:498` and `CertificateManager.java:158`). They aren't public-key algorithms, so they fall outside your rule and I left them out of the claims. MD5 and SHA-1 are weak, so you may want to replace them separately.

**Flags**
I flagged all three uses. None of them fixes P-384, RSA-3072, ML-KEM or ML-DSA, and the APKs and certificates being inspected will mostly carry RSA, ECDSA or DSA keys of various sizes. These are a reader and viewer of third-party artifacts, not the project's own key use.

**Plan** (no changes made yet)
1. Keep the APK verification and certificate parsing as they are. They have to accept whatever algorithm the inspected APK uses, so replacing them would break the tool.
2. In the certificate display, show each certificate's public-key algorithm and size, and mark ones outside the allowed set.
3. Make the fingerprint hash default to SHA-256, and keep MD5 and SHA-1 only as labelled legacy options.
4. Check the apksig version for support of newer signature schemes before ML-DSA APK signatures become relevant.
5. Add tests with RSA-2048, RSA-3072 and P-384 certificates to confirm the flagging.

```json
{"claims": [
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/treemodel/ApkSignatureNode.java", "lines": [176, 176], "algorithm": "unknown", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [42, 42], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [159, 159], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"}
]}
```