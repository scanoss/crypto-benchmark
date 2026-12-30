MD5 and SHA-1 each turn up in two places, and I judged every use safe. I read the call chains and call sites from the inventory and a grep. I did not open the source files.

- **`FileUtils.java`, line 498:** `md5Sum` calls `MessageDigest.getInstance("MD5")`. The callers use it to build identifiers, not to protect anything:
  - `PluginContext.defaultOptionsHash` and `JadxArgs` (line 868) use it for an options hash.
  - `RenameMappingsPlugin` uses it for an inputs hash.
  - `XApkLoader` uses it to name a directory.
  - Nothing checks integrity or authenticity with it, so it is safe.
- **`CertificateManager.java`, line 158:** `getThumbPrint` calls `MessageDigest.getInstance(type)`. Lines 83–84 call it with "MD5" and "SHA-1". The call chain starts at `ApkSignatureNode.writeCertificate`. It computes certificate fingerprints that are shown to the user. Nothing verifies or trusts a certificate based on them, so it is safe. Because one call covers two algorithms, I reported it as two claims on the same line.

```json
{"claims": [
{"component": "", "file": "jadx-core/src/main/java/jadx/core/utils/files/FileUtils.java", "lines": [498, 498], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [158, 158], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [158, 158], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"}
]}
```