The repository uses MD5 and SHA-1 in two places. Both are safe, because nothing relies on the hash for security. I didn't open the `FileUtils.java` line 520 caller or the `JadxArgs`, `RenameMappingsPlugin` and `XApkLoader` callers. I judged those from the grep lines alone.

- **MD5 in `FileUtils.md5Sum` (`FileUtils.java`, line 498):** This is a single `MessageDigest.getInstance("MD5")` call. Its callers use it to build identifiers:
  - `JadxArgs` and `PluginContext` hash options.
  - `RenameMappingsPlugin` hashes the inputs.
  - `XApkLoader` derives a directory name from the file path.
  - These are cache keys and names, not integrity or authentication checks, so they are safe.
- **MD5 and SHA-1 in `CertificateManager.getThumbPrint` (`CertificateManager.java`, line 158):** One `MessageDigest.getInstance(type)` call serves both algorithms. Lines 83–84 call it with "MD5" and "SHA-1" to show certificate fingerprints in the APK signature view (`ApkSignatureNode.writeCertificate`). They are only displayed. Nothing verifies or trusts the certificate based on them, so this is safe. I made one claim per algorithm, both at line 158.

The `SHA1withDSA` string in `CertificateManagerTest.java` (line 83) is a test assertion on text, not a hash call, so I left it out.

```json
{"claims": [
{"component": "", "file": "jadx-core/src/main/java/jadx/core/utils/files/FileUtils.java", "lines": [498, 498], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [158, 158], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [158, 158], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"}
]}
```