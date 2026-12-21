MD5 and SHA-1 are used in two places. Both are safe uses, because nothing relies on the hash for security.

- **`FileUtils.md5Sum`** (`FileUtils.java`, line 498) calls `MessageDigest.getInstance("MD5")`. Its callers use the result only as a cache or identity key, never to check integrity or authenticity:
  - `JadxArgs` (line 868) and `PluginContext` (line 114) build hashes of arguments and plugin state.
  - `buildInputsHash` (line 520) hashes input file timestamps.
  - `RenameMappingsPlugin` (line 42) hashes the mappings inputs.
  - `XApkLoader` (line 85) derives a directory name from the file path.
- **`CertificateManager.getThumbPrint`** (`CertificateManager.java`, line 158) computes MD5 and SHA-1 certificate fingerprints. The calls that pass the algorithm are at lines 83 and 84. The fingerprints are only shown to the user in the certificate view, and nothing verifies against them.

The `getInstance(type)` call at line 158 takes the algorithm as a parameter, so I reported it as unknown. The MD5 and SHA-1 claims are at the call sites on lines 83 and 84.

```json
{"claims": [
{"component": "", "file": "jadx-core/src/main/java/jadx/core/utils/files/FileUtils.java", "lines": [498, 500], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [83, 83], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [84, 84], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [158, 161], "algorithm": "unknown", "what": "hash", "verdict": "safe"}
]}
```