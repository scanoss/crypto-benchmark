The scanner found MD5 or SHA-1 in two places in the project's own code. Both calls are in the scanner's inventory, and I haven't opened the source files.

- **`FileUtils.java`, line 498 (MD5):** `md5Sum` is reached from `PluginContext.defaultOptionsHash`. It looks like a hash of plugin options, probably used as an identifier or for change detection. Nothing in the call chain suggests it protects anything, so I rate it **safe**.
- **`CertificateManager.java`, line 158 (MD5 and SHA-1):** One `MessageDigest.getInstance(type)` call produces certificate fingerprints. `ApkSignatureNode.writeCertificate` calls it through `generateFingerprint` and `getThumbPrint` to show an APK signing certificate's thumbprint. The scanner reports this one call as both MD5 and SHA-1, because `type` is chosen at runtime. The fingerprint is only displayed to the user, and the code doesn't use it to verify or trust the certificate. I rate it **safe**, though a person who compared these fingerprints to decide trust would be relying on a weak hash.

I gave the same call two claims, one for MD5 and one for SHA-1, since the scanner lists them separately.

```json
{"claims": [
{"component": "", "file": "jadx-core/src/main/java/jadx/core/utils/files/FileUtils.java", "lines": [498, 498], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [158, 158], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [158, 158], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"}
]}
```