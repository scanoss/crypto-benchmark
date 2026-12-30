The repository uses MD5 or SHA-1 in three places, and all three are safe. I read the hashing code in `FileUtils.java` and `CertificateManager.java`. For the other callers of `md5Sum`, I only saw the grep lines that call it. I didn't open those files.

- **`FileUtils.md5Sum` (lines 498–500):** This is the one place that creates an MD5 digest. Callers use it for cache keys and directory names:
  - `JadxArgs` (line 868) hashes the argument string.
  - `PluginContext` (line 114) hashes a plugin string.
  - `FileUtils.buildInputsHash` (line 520) hashes the input files' timestamps.
  - `RenameMappingsPlugin` (line 42) supplies the inputs hash.
  - `XApkLoader` (line 85) names an extraction directory from the xapk file path.

  Nothing in what I read relies on these hashes for security, so I marked the MD5 call safe. I reported it once, at the digest call, not at each caller.
- **`CertificateManager.getThumbPrint` (line 158):** It is called with "MD5" (line 83) and "SHA-1" (line 84) to show certificate fingerprints in the GUI. The fingerprints are only displayed, and nothing verifies or trusts them. The calls are safe, but they all go through one `MessageDigest.getInstance(type)` call. Because that call doesn't fix an algorithm, I reported it once as "unknown".
- **`CertificateManagerTest.java` (line 83):** The "SHA1withDSA" there is a string checked in the test, not a hash call, so I left it out.

```json
{"claims": [
{"component": "", "file": "jadx-core/src/main/java/jadx/core/utils/files/FileUtils.java", "lines": [498, 500], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [158, 161], "algorithm": "unknown", "what": "hash", "verdict": "safe"}
]}
```