The repository has two places that compute MD5 or SHA-1 directly. Both are safe, because nothing relies on the hash for security.

- **`FileUtils.md5Sum`** (`jadx-core/.../FileUtils.java`, lines 498–500) hashes data with MD5. The callers use it only to build cache keys and directory names:
  - `JadxArgs.java:868` hashes the argument string.
  - `PluginContext.java:114` hashes a string built from plugin data.
  - `FileUtils.buildInputsHash` (line 520) hashes the input files' modification times.
  - `RenameMappingsPlugin.java:42` hashes the mappings inputs.
  - `XApkLoader.java:85` hashes the file path to name a directory.

  Collisions here would at worst cause a stale cache, so the use is safe. I report it once, at the call in `md5Sum`.
- **`CertificateManager.getThumbPrint`** (`jadx-gui/.../CertificateManager.java`, line 158) computes MD5 and SHA-1 fingerprints of a certificate (called at lines 83–84). They are only shown to the user in the certificate view, and no trust decision depends on them, so they are safe. Both algorithms go through the one `MessageDigest.getInstance(type)` call, so I report that call once for each algorithm.

I did not count `SHA1withDSA` in `CertificateManagerTest.java:83`. It is only a string the test checks for, not a call that hashes anything.

```json
{"claims": [
{"component": "", "file": "jadx-core/src/main/java/jadx/core/utils/files/FileUtils.java", "lines": [498, 500], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [158, 161], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [158, 161], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"}
]}
```