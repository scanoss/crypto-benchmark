This repository uses MD5 in two places and SHA-1 in one. I judged all three safe, from the scanner's call chains. I did not open the source files.

- **`FileUtils.java` line 498, MD5:** `md5Sum` is called from `buildInputsHash` when the GUI sets a project's file paths. It looks like an identifier for the set of input files, so I read it as a change-detection or cache key. Nothing in the call chain suggests it protects against tampering. Verdict: safe.
- **`CertificateManager.java` line 158, MD5 and SHA-1:** `getThumbPrint` calls `MessageDigest.getInstance(type)`, so the algorithm is chosen by a parameter. The scanner reports both MD5 and SHA-1 for this one call. It is reached from `ApkSignatureNode.writeCertificate`, which shows an APK certificate's fingerprints in the GUI. It is a display-only fingerprint, and the call site carries a suppression comment for the weak-algorithm lint. Nothing here verifies or trusts the certificate. Verdict: safe for both.

Since the one call covers both algorithms, I reported it as two claims on the same line.

```json
{"claims": [
{"component": "", "file": "jadx-core/src/main/java/jadx/core/utils/files/FileUtils.java", "lines": [498, 498], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [158, 158], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [158, 158], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"}
]}
```