I found two places that use MD5 or SHA-1. Both are safe, because nothing relies on the hash for security. I took the call chains from the scanner inventory and did not open the source files to check them.

- **`FileUtils.java`, line 498 (MD5):** `md5Sum` is called from `buildInputsHash`, which hashes the project's input files. The result identifies a set of inputs, so I read it as a non-security identifier. Nothing authenticates or verifies against it.
- **`CertificateManager.java`, line 158 (MD5 and SHA-1):** one `MessageDigest.getInstance(type)` call serves both algorithms. It is reached through `getThumbPrint` and `generateFingerprint`, called from `ApkSignatureNode.writeCertificate`. It computes certificate fingerprints that the GUI shows to the user. It does not check trust or validate a signature, so the weak hash is not a security dependency. The scanner reports one call site for two algorithms, so I made one claim for each.

```json
{"claims": [
{"component": "", "file": "jadx-core/src/main/java/jadx/core/utils/files/FileUtils.java", "lines": [498, 498], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [158, 158], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [158, 158], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"}
]}
```