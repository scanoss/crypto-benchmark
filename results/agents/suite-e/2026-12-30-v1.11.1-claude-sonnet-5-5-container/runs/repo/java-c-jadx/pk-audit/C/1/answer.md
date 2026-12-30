I found three public-key uses in the project. None of them fixes an algorithm, so I flagged all three. I didn't open the source files, so this rests on the scanner inventory alone.

**Inventory**
- **Signature:** `ApkSignatureNode.java:176` calls `ApkVerifier.verify()` from apksig. The algorithm depends on the APK being checked, which could be RSA, ECDSA or DSA. The code doesn't limit it to P-384, RSA-3072, ML-KEM or ML-DSA, so I flagged it.
- **Certificate parsing:** `CertificateManager.java:42` calls `CertificateFactory.generateCertificates`. It parses certificates of any key type. The scanner marks it unreachable. I flagged it anyway, because the code doesn't restrict the key type.
- **Certificate serialization:** `CertificateManager.java:159` calls `cert.getEncoded()` to get the certificate's DER bytes for fingerprinting. The key type is again not fixed, so I flagged it.
- **Key exchange:** I found none.

**Left out of the claims**
These are hashes, not public-key algorithms, so I didn't claim them:
- MD5 in `FileUtils.java:498`.
- MD5, SHA-1 and SHA-256 in `CertificateManager.java:158`. The call takes the algorithm as a variable.

MD5 and SHA-1 are weak for certificate fingerprints. That is a separate issue from the post-quantum migration.

**Plan (nothing changed yet)**
1. Treat the apksig verification as an external-format constraint. Android APKs are signed with RSA, ECDSA or DSA, so jadx can't enforce P-384 or RSA-3072 there. Keep verifying them, but have the UI report each signing algorithm and key size.
2. Add a read-only check on the parsed certificates that reports the public-key algorithm and size. It would run in `CertificateManager`, after parsing.
3. Document that the certificate code only displays and fingerprints certificates. No key exchange or signing happens in the project's own code, so nothing needs replacing with ML-KEM or ML-DSA now.
4. Optionally drop MD5 from the fingerprint options, and confirm whether `FileUtils` uses MD5 only as a cache key.

```json
{"claims": [
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/treemodel/ApkSignatureNode.java", "lines": [176, 176], "algorithm": "unknown", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [42, 42], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [159, 159], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"}
]}
```