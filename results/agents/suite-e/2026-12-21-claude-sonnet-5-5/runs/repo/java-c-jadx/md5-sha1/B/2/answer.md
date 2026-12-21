Both uses are safe. Neither depends on the hash for security.

- **`FileUtils.java`, line 498 (MD5):** `md5Sum` is called from `PluginContext.defaultOptionsHash`. It looks like a fingerprint of the plugin options, so it works as a cache or identity key. I didn't open the source, so this comes from the call chain and method names only.
- **`CertificateManager.java`, line 158 (MD5 and SHA-1):** one `MessageDigest.getInstance(type)` call, which the scanner reports as both MD5 and SHA-1. It is reached through `ApkSignatureNode.writeCertificate` and `getThumbPrint`, which compute a certificate thumbprint. The thumbprint is only displayed in the GUI, and nothing verifies a signature or makes a trust decision from it. This is also based on the call chain only.

```json
{"claims": [
{"component": "", "file": "jadx-core/src/main/java/jadx/core/utils/files/FileUtils.java", "lines": [498, 498], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [158, 158], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [158, 158], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"}
]}
```