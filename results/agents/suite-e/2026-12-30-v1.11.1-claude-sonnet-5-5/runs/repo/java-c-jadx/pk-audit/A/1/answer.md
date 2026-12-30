I found two public-key uses in the project's own Java code. Neither fixes an algorithm in the code, so I marked both "allowed". Nothing here is flagged. I only read files and made no changes.

**Inventory**
- **Certificates:** `CertificateManager.java` lines 41-42 parse X.509 certificates with `CertificateFactory.getInstance("X.509")`. The algorithm comes from the certificate being read, so I recorded it as "unknown".
- **Signatures:** `ApkSignatureNode.java` lines 174-176 verify APK signatures with the apksig `ApkVerifier`. The signature algorithm depends on the APK, so I recorded it as "unknown". The jadx-gui code that displays an APK's signature details can show RSA or DSA keys from the APK, but the project never chooses them.
- **Key exchange:** I found none. I found no `KeyAgreement`, TLS or SSH use, and no key generation.
- **Hashes (not public-key, so I left them out of the claims):**
  - `CertificateManager.getThumbPrint` (line 158) computes MD5, SHA-1 and SHA-256 certificate fingerprints.
  - `FileUtils.java:498` uses MD5.
  - MD5 and SHA-1 are weak, but your flag rule covers public-key algorithms only.

I didn't claim the `instanceof RSAPublicKey` and `DSAPublicKey` checks in `CertificateManager.generatePublicKey` (lines 94-98). They are type checks, not calls that do cryptographic work. They do show that the display code handles DSA, which would be flagged under your rule.

**Plan (nothing changed yet)**
1. Keep the certificate parsing and the APK verification as they are. Both are read-only analysis of inputs, and they must accept legacy RSA, DSA and ECDSA files.
2. Optionally label non-compliant algorithms in the certificate view and in the APK signature view. That would cover DSA and RSA keys under 3072 bits.
3. Optionally replace the MD5 and SHA-1 fingerprints once users no longer need them.

```json
{"claims": [
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [41, 42], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/treemodel/ApkSignatureNode.java", "lines": [174, 176], "algorithm": "unknown", "what": "signature", "verdict": "allowed"}
]}
```