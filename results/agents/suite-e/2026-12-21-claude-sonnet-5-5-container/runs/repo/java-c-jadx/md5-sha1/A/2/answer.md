This repository uses MD5 and SHA-1 in three places, and none of them depends on the hash for security.

1. **`FileUtils.md5Sum`** (`FileUtils.java`, line 498) calls `MessageDigest.getInstance("MD5")`. Its callers use the digest only as a cache or identity key:
   - `JadxArgs` (line 868) and `PluginContext` (line 114) hash settings and plugin state.
   - `RenameMappingsPlugin` (line 42) builds the hash of the mapping inputs.
   - `XApkLoader` (line 85) derives a directory name from the file path.
   - `buildInputsHash` (line 520) hashes input file timestamps.

   An attacker gains nothing by forging a collision here, so I marked it safe.
2. **MD5 certificate thumbprint** (`CertificateManager.java`, line 83) goes through `getThumbPrint`, which calls `MessageDigest.getInstance(type)` at line 158. The result is a fingerprint shown to the user in the GUI. Nothing verifies or trusts it, so I marked it safe.
3. **SHA-1 certificate thumbprint** (`CertificateManager.java`, line 84) is the same display-only fingerprint. I marked it safe.

I did not count `SHA1withDSA` in `CertificateManagerTest.java` (line 83). It is a string the test checks for in the output, not a call that performs a hash.

```json
{"claims": [
{"component": "", "file": "jadx-core/src/main/java/jadx/core/utils/files/FileUtils.java", "lines": [498, 500], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [83, 83], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [84, 84], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"}
]}
```