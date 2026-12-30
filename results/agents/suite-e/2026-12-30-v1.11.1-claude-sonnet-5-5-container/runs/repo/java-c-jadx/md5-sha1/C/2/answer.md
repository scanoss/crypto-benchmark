This repository uses MD5 and SHA-1 in two places. Nothing relies on either hash for security. I didn't open the source files beyond the scanner's call chains and a grep of the matching lines.

- **`FileUtils.md5Sum`** (`FileUtils.java:498`) calls `MessageDigest.getInstance("MD5")`. Its callers use the digest to build identifiers:
  - `JadxArgs` and `PluginContext` hash their settings and inputs.
  - The rename-mappings plugin hashes its inputs.
  - `XApkLoader` hashes a file path to make a directory name.
  - The scanner's call chain shows `JadxProject.setFilePaths` reaching it through `buildInputsHash`.

  I read these as cache keys and change detection, with no adversary involved, so the verdict is safe.
- **`CertificateManager.getThumbPrint`** (`CertificateManager.java:158`) calls `MessageDigest.getInstance(type)`. Lines 83–84 call it with "MD5" and "SHA-1". It produces the certificate fingerprints that `ApkSignatureNode.writeCertificate` shows in the GUI. The code only displays them and verifies nothing with them, so the verdict is safe. The scanner reports this one call as two findings, one for MD5 and one for SHA-1, so I list it as two claims.

```json
{"claims": [
{"component": "", "file": "jadx-core/src/main/java/jadx/core/utils/files/FileUtils.java", "lines": [498, 498], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [158, 158], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [158, 158], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"}
]}
```