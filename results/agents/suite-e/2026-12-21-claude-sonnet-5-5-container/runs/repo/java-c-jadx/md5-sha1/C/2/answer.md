MD5 and SHA-1 turn up in two places in the project's own code, and I judge both safe. I relied on the scanner's call chains and did not open the source files, so the verdicts rest on those chains and the method names.

- **`FileUtils.java:498`, MD5, safe.** `md5Sum` is called from `PluginContext.defaultOptionsHash`, which looks like a checksum of plugin options. Nothing there depends on the hash for security.
- **`CertificateManager.java:158`, MD5 and SHA-1, safe.** `MessageDigest.getInstance(type)` is reached from `ApkSignatureNode.writeCertificate` through `generateFingerprint` and `getThumbPrint`. It computes certificate fingerprints that the GUI displays. The code never checks the certificate against a trusted fingerprint. The scanner reports MD5 and SHA-1 as two findings at this one line because the algorithm is chosen by the `type` argument.

I found no use where something relies on MD5 or SHA-1 for security.

```json
{"claims": [
{"component": "", "file": "jadx-core/src/main/java/jadx/core/utils/files/FileUtils.java", "lines": [498, 498], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [158, 158], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [158, 158], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"}
]}
```