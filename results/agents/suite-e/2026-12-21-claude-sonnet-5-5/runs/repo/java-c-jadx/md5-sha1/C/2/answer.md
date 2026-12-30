The repository uses MD5 or SHA-1 in two places. I judged both safe. I went by the scanner's call chains and the matched lines. I didn't open the surrounding code.

- **`FileUtils.java:498` (MD5):** `md5Sum` is reached from `PluginContext.defaultOptionsHash`. It looks like a fingerprint of plugin options, not a security check. Nothing here depends on collision resistance, so I rated it safe.
- **`CertificateManager.java:158` (MD5 and SHA-1):** `getThumbPrint` computes certificate fingerprints. Lines 83 and 84 pass `"MD5"` and `"SHA-1"` and label them for display. The caller is `ApkSignatureNode.writeCertificate`, which shows the APK signing certificate in the GUI. The code doesn't use the fingerprints to verify or trust anything. The one `MessageDigest.getInstance(type)` call at line 158 serves both algorithms, so I listed it twice.

```json
{"claims": [
{"component": "", "file": "jadx-core/src/main/java/jadx/core/utils/files/FileUtils.java", "lines": [498, 498], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [158, 158], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [158, 158], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"}
]}
```