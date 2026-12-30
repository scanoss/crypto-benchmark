The repository uses MD5 or SHA-1 in two places. I judged both safe from the scanner's call chains and the match lines. I did not open the source files.

1. **`FileUtils.java:498`, MD5 (safe).** `md5Sum` is called from `buildInputsHash`, which `JadxProject.setFilePaths` calls when files are added in the GUI. It fingerprints the set of input files, so it works as an identifier. Nothing in the chain uses it for authentication or integrity.
2. **`CertificateManager.java:158`, MD5 and SHA-1 (safe).** `getThumbPrint` and `generateFingerprint` pick the algorithm through a `type` parameter. `ApkSignatureNode.writeCertificate` calls them to show the certificate's fingerprints in the GUI. The fingerprint is shown to the user, and the code does not verify or trust anything with it. The line carries a `lgtm [java/weak-cryptographic-algorithm]` suppression comment. The scanner reports this one call as both MD5 and SHA-1, so there is one claim for each.

```json
{"claims": [
{"component": "", "file": "jadx-core/src/main/java/jadx/core/utils/files/FileUtils.java", "lines": [498, 498], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [158, 158], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [158, 158], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"}
]}
```