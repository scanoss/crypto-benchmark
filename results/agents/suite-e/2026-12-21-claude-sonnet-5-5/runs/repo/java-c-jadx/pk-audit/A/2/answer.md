**Inventory.** I found no key exchange in the project. It has no public-key generation or encryption either. Its crypto uses are certificate parsing, APK signature verification and hashing.

- `CertificateManager.java:41-42` parses X.509 certificates. The algorithm is set by the certificate, not the code, so it is "unknown". I marked it allowed because the call itself names no flagged algorithm.
- `ApkSignatureNode.java:174-176` verifies APK signatures with apksig's `ApkVerifier`. The signature algorithm comes from the APK (RSA, ECDSA or DSA), so it is "unknown". I marked it allowed because the call doesn't name an algorithm.
- `CertificateManager.java:158-161` is the certificate thumbprint hash. It is called with MD5, SHA-1 and SHA-256 from lines 83-85. The call at line 158 takes the algorithm as a parameter, so I report it once, as "unknown". It is a hash, not a public-key algorithm, so I marked it allowed.
- `FileUtils.java:498` computes an MD5 file hash. It is not a public-key algorithm, so I marked it allowed.

**Flagged.** Nothing in the code names a public-key algorithm outside P-384, RSA-3072, ML-KEM and ML-DSA. MD5 and SHA-1 are weak hashes, but they are outside the public-key rule. APK signatures may be RSA, ECDSA or DSA of any size. I can't tell which from the code, so I flagged none of them.

**Plan (no changes made).**
1. Keep the thumbprint display of MD5 and SHA-1, since it only shows fingerprints to the user. Consider labelling those two as legacy.
2. Replace the MD5 file hash in `FileUtils.md5Sum` with SHA-256 if it is not used for compatibility.
3. For the APK verification, report the actual algorithm of each signer at runtime, so a later migration can flag weak keys.

```json
{"claims": [
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [41, 42], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/treemodel/ApkSignatureNode.java", "lines": [174, 176], "algorithm": "unknown", "what": "signature", "verdict": "allowed"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [158, 161], "algorithm": "unknown", "what": "hash", "verdict": "allowed"},
{"component": "", "file": "jadx-core/src/main/java/jadx/core/utils/files/FileUtils.java", "lines": [498, 499], "algorithm": "MD5", "what": "hash", "verdict": "allowed"}
]}
```