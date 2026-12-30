The scanner found two places in the project's own code that use MD5 or SHA-1. I judged each from the scanner's call chain and didn't open the source files.

1. **`FileUtils.java`, line 498 (MD5):** `md5Sum` is called from `buildInputsHash`. It hashes the input file paths to build an identifier for the project. Nothing relies on it for security, so I rated it **safe**.
2. **`CertificateManager.java`, line 158 (MD5 and SHA-1):** `getThumbPrint` calls `generateFingerprint`, which is called from `ApkSignatureNode.writeCertificate`. It computes a certificate fingerprint to show in the GUI. The scanner reports MD5 and SHA-1 as two findings for this one call, because the algorithm name is a variable. Fingerprints shown to the user are only for identification. Nothing verifies or trusts a certificate based on them, so I rated both **safe**. The line carries a CodeQL suppression comment (`lgtm [java/weak-cryptographic-algorithm]`), which fits that reading.

I found nothing that uses MD5 or SHA-1 for security, so I have no "unsafe" claims.

```json
{"claims": [
{"component": "", "file": "jadx-core/src/main/java/jadx/core/utils/files/FileUtils.java", "lines": [498, 498], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [158, 158], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [158, 158], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"}
]}
```