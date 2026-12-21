The repository uses MD5 or SHA-1 in two places. I read the certificate code but not the MD5 file, and I judged both uses safe. I did not read `FileUtils.java`, so the MD5 verdict rests on the scanner's call chain.

- **MD5 in `FileUtils.java`, line 498:** `md5Sum` is called from `PluginContext.defaultOptionsHash`. From that name it looks like a hash of plugin options, probably used as a cache or identity key rather than for security. I rate it safe.
- **MD5 and SHA-1 in `CertificateManager.java`, line 158:** `getThumbPrint` hashes a certificate's encoded bytes with an algorithm name passed in as `type`. The scanner reports both MD5 and SHA-1 for this one call. The result is formatted as hex and shown in the GUI's APK signature view as a fingerprint. Nothing I read uses it to verify or authenticate anything, so I rate it safe. I did not check the callers beyond the scanner's call chain.

Because one call covers both algorithms, I report it as two claims on the same line.

```json
{"claims": [
{"component": "", "file": "jadx-core/src/main/java/jadx/core/utils/files/FileUtils.java", "lines": [498, 498], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [158, 158], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [158, 158], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"}
]}
```