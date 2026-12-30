I found no key exchange in the project. It has three public-key uses: one signature verification and two certificate operations. I changed no files.

**Inventory**
- `ApkSignatureNode.java:176` calls `ApkVerifier.verify()` from apksig. It verifies APK signatures, and the call doesn't fix an algorithm. Real APKs use RSA, ECDSA or DSA, with whatever key size the APK's signer chose.
- `CertificateManager.java:42` parses certificates with `CertificateFactory.generateCertificates`. The scanner marks it unreachable, and it doesn't fix an algorithm.
- `CertificateManager.java:159` calls `cert.getEncoded()` to get the DER bytes of a certificate. It doesn't fix an algorithm.

**Flags**
- I flagged all three because none can be shown to be P-384, RSA-3072, ML-KEM or ML-DSA. The algorithm and key size come from the input being inspected, not from the code.
- The MD5, SHA-1 and SHA-256 `MessageDigest` calls are hashes, not public-key algorithms, so I left them out of the claims. They are used for file and certificate fingerprints. MD5 and SHA-1 are weak, but the fingerprints are display and identification only.

**Plan (nothing executed yet)**
1. Keep the signature verification and certificate parsing as they are. jadx only inspects third-party APKs, so it has to accept whatever algorithms they use. Replacing them would break the tool.
2. Add a report in the APK signature view that shows each certificate's public-key algorithm and size, so non-allowed algorithms are visible to users. Read it from `X509Certificate.getPublicKey()`.
3. Switch the fingerprint output at `CertificateManager.java:158` to SHA-256 by default. Keep MD5 and SHA-1 only for display, because other tools still show them.
4. Replace MD5 in `FileUtils.buildInputsHash` with SHA-256. This is an optional cleanup.
5. Re-run the inventory after the changes.

```json
{"claims": [
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/treemodel/ApkSignatureNode.java", "lines": [176, 176], "algorithm": "unknown", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [42, 42], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [159, 159], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"}
]}
```