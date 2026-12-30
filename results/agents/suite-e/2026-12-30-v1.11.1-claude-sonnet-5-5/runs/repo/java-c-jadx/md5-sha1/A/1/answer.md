MD5 and SHA-1 show up in two places in this repository, and I found no use that relies on either hash for security.

- **MD5 in `FileUtils.md5Sum` (`FileUtils.java`, lines 496–504):** this one `MessageDigest.getInstance("MD5")` call sits behind several callers. They are `JadxArgs` line 868, `PluginContext` line 114, `RenameMappingsPlugin` line 42, `XApkLoader` line 85 and `buildInputsHash` (line 520). All of them build cache keys or fingerprints, such as a hash of the arguments, of the plugin options, of the input files' timestamps, or of an xapk path used as a directory name. Nothing authenticates or verifies against it, so I marked it safe.
- **MD5 and SHA-1 in `CertificateManager.getThumbPrint` (`CertificateManager.java`, line 158):** the GUI calls this at lines 83 and 84 with "MD5" and "SHA-1". It shows certificate fingerprints in the certificate details view. The hash is only displayed to the user, and the code doesn't use it to trust or verify the certificate. I marked both safe. The same method is also called with SHA-256 on line 85, which is outside this question.

`CertificateManagerTest.java` mentions "SHA1withDSA" at line 83. That is a string the test checks for in the output, not a call that hashes anything, so I left it out.

```json
{"claims": [
{"component": "", "file": "jadx-core/src/main/java/jadx/core/utils/files/FileUtils.java", "lines": [498, 500], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [158, 161], "algorithm": "unknown", "what": "hash", "verdict": "safe"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [83, 83], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [84, 84], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"}
]}
```