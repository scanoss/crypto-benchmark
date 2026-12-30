I found two places that use MD5 or SHA-1, and I judged both safe. The scanner's call chains are the only evidence I looked at. I did not open the source files.

1. **`FileUtils.java`, line 498 (MD5).** `md5Sum` is called from `buildInputsHash`. That function hashes the project's input files, which looks like a cache or identity key. Nothing in the chain suggests a security decision depends on it, so I marked it safe.
2. **`CertificateManager.java`, line 158 (MD5 and SHA-1).** One `MessageDigest.getInstance(type)` call produces both hashes, so the scanner reports it twice. It is reached through `getThumbPrint` and `generateFingerprint`, from `ApkSignatureNode.writeCertificate`. It computes certificate fingerprints so the GUI can display them. Nothing in the chain suggests it verifies or trusts a certificate, so I marked it safe. I made one claim for each algorithm.

```json
{"claims": [
{"component": "", "file": "jadx-core/src/main/java/jadx/core/utils/files/FileUtils.java", "lines": [498, 498], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [158, 158], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [158, 158], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"}
]}
```