The inventory shows two places in the project that use MD5 or SHA-1. Both are safe, non-cryptographic uses. I read the code at both and did not search beyond the inventory's results.

- **`FileUtils.java`, line 498 (MD5):** `md5Sum` hashes a string built from the input file paths and their timestamps (`buildInputsHash`). The result identifies the set of input files, which looks like a cache or project key. It protects nothing against an attacker, so this is **safe**.
- **`CertificateManager.java`, line 158 (MD5 and SHA-1):** `getThumbPrint` hashes a certificate's encoded bytes and formats the digest as hex. The GUI shows this as the certificate fingerprint in the APK signature view. Nothing verifies or trusts the value, so this is **safe**. The algorithm is chosen by the `type` argument, so the inventory lists this one call as both MD5 and SHA-1. I report it once per algorithm.

```json
{"claims": [
{"component": "", "file": "jadx-core/src/main/java/jadx/core/utils/files/FileUtils.java", "lines": [498, 498], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [158, 158], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [158, 158], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"}
]}
```