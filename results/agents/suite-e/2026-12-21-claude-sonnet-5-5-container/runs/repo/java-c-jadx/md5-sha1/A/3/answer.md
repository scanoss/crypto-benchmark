The repository uses MD5 or SHA-1 in three places. All three are safe, because nothing relies on the hash for security.

- **`FileUtils.java`, line 498:** `md5Sum` calls `MessageDigest.getInstance("MD5")`. Its callers use the result as a cache key or directory name, not for security:
  - `JadxArgs.java` line 868 hashes the arguments string.
  - `PluginContext.java` line 114 hashes a string.
  - `RenameMappingsPlugin.java` line 42 hashes the mappings inputs.
  - `XApkLoader.java` line 85 builds a directory name from the file path.
  - `FileUtils.buildInputsHash` hashes the timestamps of the input files.
- **`CertificateManager.java`, line 158:** `getThumbPrint` is called with "MD5" (line 83) and with "SHA-1" (line 84). It computes certificate fingerprints that the GUI shows to the user, next to a SHA-256 one. Nothing verifies anything with them, so this is display only. I marked the MD5 and SHA-1 claims at this line as safe. `getThumbPrint` is a single call, so each claim covers lines 158–161.

The "SHA1withDSA" match in `CertificateManagerTest.java` is only an assertion on a string. It isn't a call that performs a hash, so I left it out.

```json
{"claims": [
{"component": "", "file": "jadx-core/src/main/java/jadx/core/utils/files/FileUtils.java", "lines": [498, 500], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [158, 161], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [158, 161], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"}
]}
```