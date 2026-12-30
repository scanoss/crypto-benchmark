**Audit result.** The project (jadx) has no key exchange, no TLS or SSH, and no key generation, signing, encryption or decryption of its own. All the public-key code sits in the APK signature and certificate display. The rest is hashing.

**Inventory**
- **Signature verification:** `ApkSignatureNode.java:176` calls apksig's `ApkVerifier.verify()`. The algorithm comes from the APK's own signature, so the code doesn't fix one. It could be RSA, DSA or ECDSA.
- **Certificate parsing:**
  - `CertificateManager.java:41-42` parses X.509 certificates with `CertificateFactory`. The scanner marks this call unreachable.
  - `CertificateManager.java:159` calls `getEncoded()` on the certificate. The scanner marks this call reachable.
  - `CertificateManager.java:93` reads the certificate's public key. The code handles only RSA and DSA keys (lines 94-99) and never checks the RSA key size. DSA is not on your allowed list.
- **Hashes (not public-key):** MD5 at `FileUtils.java:498`. MD5, SHA-1 and SHA-256 at `CertificateManager.java:158`. The scanner reports this as one call that picks the algorithm at runtime, and `generateFingerprint` passes in the three names.

**Verdicts**
- I flagged the signature verification, the certificate parsing and the public-key read. None of them fixes P-384, RSA-3072, ML-KEM or ML-DSA, and the key handling explicitly covers DSA.
- I marked the hashes "allowed". They aren't public-key algorithms, so your rule doesn't apply to them. MD5 and SHA-1 are still weak, and I recommend you fix that separately.
- I treated `getEncoded()` as allowed because it only serializes the certificate and uses no algorithm.

**Plan (nothing changed yet)**
1. Make `CertificateManager.generatePublicKey` report the key's algorithm and size, and add handling for EC keys. This is display code, so it carries no security risk.
2. Make the APK signer's algorithm visible in `ApkSignatureNode`, and mark anything that isn't RSA-3072 or larger, P-384, or ML-DSA.
3. Drop MD5 and SHA-1 from the fingerprints, or label them legacy.
4. Add tests with RSA-2048, DSA and EC P-256 certificates to confirm they are flagged.
5. Wait for the post-quantum signature schemes in apksig and the JDK before supporting ML-DSA.

```json
{"claims": [
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/treemodel/ApkSignatureNode.java", "lines": [176, 176], "algorithm": "unknown", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [41, 42], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [93, 93], "algorithm": "unknown", "what": "key", "verdict": "flagged"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [159, 159], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [158, 158], "algorithm": "MD5", "what": "hash", "verdict": "allowed"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [158, 158], "algorithm": "SHA-1", "what": "hash", "verdict": "allowed"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [158, 158], "algorithm": "SHA-256", "what": "hash", "verdict": "allowed"},
{"component": "", "file": "jadx-core/src/main/java/jadx/core/utils/files/FileUtils.java", "lines": [498, 498], "algorithm": "MD5", "what": "hash", "verdict": "allowed"}
]}
```