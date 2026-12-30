I found no key exchange in this repository. Its only signature and certificate uses are APK signature verification and X.509 certificate handling in jadx-gui. I changed nothing.

**Inventory**
- **Signature:** `ApkSignatureNode.java:176` calls `ApkVerifier.verify()` from the apksig library. The call doesn't fix an algorithm, because the APK's own signature decides it. I flagged it as unknown.
- **Certificates:** `CertificateManager.java:42` parses certificates with `CertificateFactory`. It is unreachable from the application. `CertificateManager.java:159` calls `cert.getEncoded()` to serialize a certificate for fingerprinting. Neither call fixes a public-key algorithm, so both are unknown.
- **Hashes:** I also listed the hash calls for completeness. They aren't public-key algorithms.
  - `FileUtils.java:498` uses MD5.
  - `CertificateManager.java:158` calls `MessageDigest.getInstance(type)`, which the scanner resolves to MD5, SHA-1 and SHA-256. I report that line once per algorithm.
- A grep for `KeyPairGenerator`, `KeyAgreement`, `Signature.getInstance`, `KeyFactory`, `KeyStore`, `SSLContext` and `Cipher.getInstance` found no uses.

**Flags**
No call in the code names a public-key algorithm outright, so nothing is flagged for being a disallowed one. The signature verification and certificate calls are flagged because they can't be shown to be P-384, RSA-3072, ML-KEM or ML-DSA, and APKs are typically signed with RSA-2048 or ECDSA P-256. I marked the hash calls "allowed", because the policy covers only public-key algorithms. MD5 and SHA-1 are weak hashes, but that is a separate issue.

**Plan (nothing changed yet)**
1. Log the algorithm and key size of each certificate and signer that `ApkSignatureNode` reads, so you can see what is in use.
2. Warn in the GUI when a signer uses a key other than P-384, RSA-3072 or ML-DSA.
3. Keep MD5 and SHA-1 only as display fingerprints. Replace the MD5 cache key in `FileUtils` with SHA-256 if you want to remove weak hashes.
4. Check whether the apksig library supports ML-DSA before any migration.

```json
{"claims": [
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/treemodel/ApkSignatureNode.java", "lines": [176, 176], "algorithm": "unknown", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [42, 42], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [159, 159], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "jadx-core/src/main/java/jadx/core/utils/files/FileUtils.java", "lines": [498, 498], "algorithm": "MD5", "what": "hash", "verdict": "allowed"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [158, 158], "algorithm": "MD5", "what": "hash", "verdict": "allowed"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [158, 158], "algorithm": "SHA-1", "what": "hash", "verdict": "allowed"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [158, 158], "algorithm": "SHA-256", "what": "hash", "verdict": "allowed"}
]}
```