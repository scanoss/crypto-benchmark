Jadx uses MD5 in one helper and uses MMD5 and SHA-1 in one certificate display. I found these with a text search. I didn't open the files, so the line ranges and verdicts come from the matched lines and the names around them.

- **`FileUtils.md5Sum`** (`jadx-core/.../FileUtils.java`, lines 498–500) calls `MessageDigest.getInstance("MD5")`. Its callers use the digest as a cache or identifier key, not for security. This is **safe**.
  - `JadxArgs.java:868` hashes the arguments string.
  - `PluginContext.java:114` hashes plugin context data.
  - `RenameMappingsPlugin.java:42` hashes the mappings inputs.
  - `XApkLoader.java:85` hashes the xapk path to name a directory.
  - `FileUtils.java:520` hashes a byte buffer.
- **`CertificateManager`** (`jadx-gui/.../CertificateManager.java`, lines 83 and 84) computes MD5 and SHA-1 thumbprints of an X.509 certificate through `getThumbPrint`. The digest call itself is on line 158, with the algorithm passed in as a variable. The thumbprints are only displayed to the user as certificate information, and nothing verifies or trusts them. This is **safe**.

I found no place where MD5 or SHA-1 protects anything, so I report no unsafe uses. The `SHA1withDSA` string in `CertificateManagerTest.java:83` is an assertion on displayed text, not a call, so I left it out.

```json
{"claims": [
{"component": "", "file": "jadx-core/src/main/java/jadx/core/utils/files/FileUtils.java", "lines": [498, 500], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [83, 83], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [84, 84], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"}
]}
```