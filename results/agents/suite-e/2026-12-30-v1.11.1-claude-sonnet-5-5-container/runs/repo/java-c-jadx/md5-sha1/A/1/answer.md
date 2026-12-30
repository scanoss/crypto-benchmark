The repository uses MD5 and SHA-1 in two places. Both are safe, because nothing relies on the hash for security.

- **`FileUtils.md5Sum`** (`FileUtils.java`, lines 498–500) is the one MD5 call. It computes an MD5 digest and hex-encodes it. Callers use it only for cache keys and directory names:
  - the inputs-hash string in `JadxArgs` (line 868);
  - the plugin hash in `PluginContext` (line 114);
  - the inputs hash in `buildInputsHash` (line 520), which covers file modification times;
  - the rename-mappings plugin's inputs hash (`RenameMappingsPlugin`, line 42);
  - the temporary directory name in `XApkLoader` (line 85).

  Since no caller uses it for authentication or integrity, I rated it safe.
- **`CertificateManager.getThumbPrint`** (`CertificateManager.java`, line 158) calls `MessageDigest.getInstance(type)`, and lines 83–84 call it with "MD5" and "SHA-1". It computes certificate fingerprints that the GUI displays for the user to read. They are not used to verify or trust anything, so I rated both safe. Because one `getInstance(type)` call serves both algorithms, I reported it as two claims on the same line.

`CertificateManagerTest.java` mentions "SHA1withDSA" only as an expected string in a test assertion, so I did not count it as a use.

```json
{"claims": [
{"component": "", "file": "jadx-core/src/main/java/jadx/core/utils/files/FileUtils.java", "lines": [498, 500], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [83, 83], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [84, 84], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"}
]}
```