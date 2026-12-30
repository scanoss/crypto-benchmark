The inventory shows two places. Both are safe, non-cryptographic uses.

1. **`FileUtils.java` line 498** computes an MD5 checksum in `md5Sum`. It is reached from `PluginContext.defaultOptionsHash`, which hashes plugin options. That looks like change detection or cache keying, and nothing in the call chain suggests a security decision depends on it. I judged this from the call chain alone and did not read the file.
2. **`CertificateManager.java` line 158** calls `MessageDigest.getInstance(type)`, where `type` is MD5 or SHA-1. The scanner reports it as two findings, one for each algorithm, on the same call. It computes a certificate fingerprint (thumbprint) that the GUI shows for an APK signature. The value is displayed for information and is not used to verify anything, so I rated it safe. I counted one use per algorithm.

```json
{"claims": [
{"component": "", "file": "jadx-core/src/main/java/jadx/core/utils/files/FileUtils.java", "lines": [498, 498], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [158, 158], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [158, 158], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"}
]}
```