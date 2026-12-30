I found three places where the code computes an MD5 or SHA-1 digest. In each one, nothing relies on the hash for security.

- **`FileUtils.md5Sum`** (`jadx-core/.../FileUtils.java`, lines 496–504) is the one place that calls `MessageDigest.getInstance("MD5")`. Its callers use the digest only as a cache key or directory name. Those callers are the `JadxArgs` hash (line 868), `PluginContext` (line 114), `buildInputsHash` (line 520), `RenameMappingsPlugin` (line 42) and `XApkLoader` (line 85). I did not trace how each caller uses the result beyond that. A collision would at worst give a stale cache, not break any security check, so I rated it safe.
- **`CertificateManager.getThumbPrint(x509cert, "MD5")`** (`jadx-gui/.../CertificateManager.java`, line 83) computes a certificate fingerprint and shows it in the GUI. It is display-only and safe.
- **`CertificateManager.getThumbPrint(x509cert, "SHA-1")`** (line 84) does the same for SHA-1. It is also display-only and safe.

The actual digest call inside `getThumbPrint` is at lines 156–163. I attached the MD5 and SHA-1 claims to the lines that request each algorithm.

`CertificateManagerTest.java` line 83 only checks for the string "SHA1withDSA" in the output. It doesn't compute a hash, so I left it out.

```json
{"claims": [
{"component": "", "file": "jadx-core/src/main/java/jadx/core/utils/files/FileUtils.java", "lines": [498, 500], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [83, 83], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [84, 84], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"}
]}
```