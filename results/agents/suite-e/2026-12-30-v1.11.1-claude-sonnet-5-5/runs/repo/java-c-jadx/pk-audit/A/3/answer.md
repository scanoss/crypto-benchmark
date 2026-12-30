I found no key exchange and no signing or verifying calls. The project is jadx, a decompiler. Its only cryptographic code reads certificates and computes hashes.

**Inventory**
- **Certificate parsing:** `CertificateManager.java:41-42` calls `CertificateFactory.getInstance("X.509")` and `generateCertificates`. The call doesn't fix a public-key algorithm, so I marked it allowed.
- **Certificate fingerprints:** `CertificateManager.java:158` calls `MessageDigest.getInstance(type)`. It is called with MD5, SHA-1 and SHA-256 from lines 83–85. The algorithm comes from a variable, so I recorded it as "unknown". It's a hash, not a public-key algorithm, so I marked it allowed. MD5 and SHA-1 are weak hashes, but they fall outside your public-key rule.
- **File hash:** `FileUtils.java:498` calls `MessageDigest.getInstance("MD5")`. It's also a hash, so I marked it allowed.
- **Certificate inspection:** `CertificateManager.java:93-123` reads the certificate's public key and branches on RSA or DSA. It only reads fields and does no crypto operation, so I didn't report it as a use. Any DSA certificate shown in the GUI would be a flagged algorithm, though. Its key size isn't checked either, so RSA keys below 3072 bits aren't flagged.

**Plan (nothing changed yet)**
1. Show a warning in the certificate view when the key is DSA, RSA below 3072 bits, or an EC curve other than P-384.
2. Keep MD5 and SHA-1 only as display fingerprints, and add a comment saying so.
3. Check that `FileUtils.java:498` uses MD5 only for non-security purposes, such as cache keys. If it does, leave it as is.
4. Add tests for the RSA, DSA and EC display paths.

```json
{"claims": [
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [41, 42], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [158, 161], "algorithm": "unknown", "what": "hash", "verdict": "allowed"},
{"component": "", "file": "jadx-core/src/main/java/jadx/core/utils/files/FileUtils.java", "lines": [498, 498], "algorithm": "MD5", "what": "hash", "verdict": "allowed"}
]}
```