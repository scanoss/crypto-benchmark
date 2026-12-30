The repository uses MD5 or SHA-1 in three places, and I judged all three safe.

1. **`FileUtils.md5Sum`** (`FileUtils.java:498`) computes an MD5 digest. Its callers use the result only as a cache key or directory name, not for security:
   - the inputs hash (`JadxArgs`, `PluginContext`, `buildInputsHash`);
   - the rename-mappings inputs hash;
   - the XAPK extraction directory name.

   It hashes file timestamps and paths, so nothing depends on collision resistance. Safe.
2. **MD5 certificate thumbprint** (`CertificateManager.java:83`) is a fingerprint shown in the certificate viewer. It is informational only and nothing verifies against it. Safe.
3. **SHA-1 certificate thumbprint** (`CertificateManager.java:84`) is the same kind of display-only fingerprint. Safe.

The `SHA1withDSA` string in `CertificateManagerTest.java` is only an assertion on text. It doesn't call a hash, so I left it out.

I couldn't run Bash in this session. I worked only from the Grep and Read results, which covered the hash calls and the `md5Sum` call sites.

```json
{"claims": [
{"component": "", "file": "jadx-core/src/main/java/jadx/core/utils/files/FileUtils.java", "lines": [498, 500], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [83, 83], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [84, 84], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"}
]}
```