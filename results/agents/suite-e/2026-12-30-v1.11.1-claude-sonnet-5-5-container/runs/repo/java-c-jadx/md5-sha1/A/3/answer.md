I found three places where the repository computes MD5 or SHA-1. All three are safe, because nothing relies on the hash for security.

- **`FileUtils.md5Sum`** (`FileUtils.java`, line 498): this is the one place that creates an MD5 digest. Its callers use the result only as a cache key or directory name:
  - `JadxArgs` (line 868) hashes the argument string.
  - `PluginContext` (line 114) hashes a plugin string.
  - `RenameMappingsPlugin` (line 42) hashes the mappings inputs.
  - `XApkLoader` (line 85) hashes the file path to name a directory.
  - `buildInputsHash` (line 520) hashes input file timestamps.
  
  I did not read the callers in `JadxArgs`, `PluginContext`, `RenameMappingsPlugin` or `XApkLoader` to confirm these uses. I took them from the call sites and method names. `buildInputsHash` I did read.
- **`CertificateManager.getThumbPrint`** (line 158, called with `"MD5"` on line 83 and `"SHA-1"` on line 84): it computes certificate fingerprints that the GUI displays. This is informational only, and no trust decision depends on it. The same method also produces a SHA-256 fingerprint on line 85, which is outside your question.

One more match, `SHA1withDSA` in `CertificateManagerTest` (line 83), is only a string checked in a test assertion. It is not a call that performs a hash, so I left it out.

```json
{"claims": [
{"component": "", "file": "jadx-core/src/main/java/jadx/core/utils/files/FileUtils.java", "lines": [498, 500], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [158, 162], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [158, 162], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"}
]}
```