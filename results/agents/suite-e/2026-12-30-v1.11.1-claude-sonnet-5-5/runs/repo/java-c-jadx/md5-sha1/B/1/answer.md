The inventory shows two places that use MD5 or SHA-1. The scanner reports the same call at `CertificateManager.java` line 158 twice, once as MD5 and once as SHA-1, because the algorithm name is passed in as a variable. I rated both uses safe. I judged that from the call chains and the code snippets the inventory returned. I didn't open the source files.

- **`FileUtils.java`, line 498 (MD5):** `md5Sum` is called from `buildInputsHash`. The hash is a fingerprint of the project's input files, so I read it as an identifier or cache key. Nothing in the call chain uses it for authentication or integrity against an attacker. **Safe.**
- **`CertificateManager.java`, line 158 (MD5 and SHA-1):** `generateFingerprint` and `getThumbPrint` compute certificate thumbprints. They are called from `ApkSignatureNode.writeCertificate`, which displays the APK signing certificate in the GUI. The thumbprint is shown to the user, and nothing in the chain checks trust against it. **Safe.**

```json
{"claims": [
{"component": "", "file": "jadx-core/src/main/java/jadx/core/utils/files/FileUtils.java", "lines": [498, 498], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [158, 158], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [158, 158], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"}
]}
```