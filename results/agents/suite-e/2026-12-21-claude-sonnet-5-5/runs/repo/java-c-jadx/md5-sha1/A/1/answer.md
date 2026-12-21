I found three places where MD5 or SHA-1 is computed, and all three are safe. In each one the hash is only a cache key or a display value, and nothing relies on it for security.

- **`FileUtils.md5Sum` (`FileUtils.java`, lines 496–504):** This is the one call that creates the MD5 digest. Its callers use it only to build cache keys and directory names:
  - `JadxArgs` line 868 hashes the argument string.
  - `PluginContext` line 114 hashes a string for the plugin.
  - `RenameMappingsPlugin` line 42 hashes the mappings inputs.
  - `XApkLoader` line 85 hashes the file path to name a directory.
  - `buildInputsHash` hashes file timestamps.

  A collision would at worst cause a cache mismatch.
- **`CertificateManager.getThumbPrint` (`CertificateManager.java`, line 158):** This computes the digest, and lines 83 and 84 call it with MD5 and SHA-1. It shows certificate fingerprints in the GUI, next to a SHA-256 one. It is informational only and does not verify anything.

The `SHA1withDSA` string in `CertificateManagerTest` line 83 is a signature-algorithm name that the test checks for in output. It is not a hash call, so I did not report it.

```json
{"claims": [
{"component": "", "file": "jadx-core/src/main/java/jadx/core/utils/files/FileUtils.java", "lines": [498, 500], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [83, 83], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [84, 84], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"}
]}
```