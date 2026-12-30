The MD5 in `FileUtils.md5Sum` is used for cache keys and directory names. The certificate thumbprints are display-only. Nothing relies on either hash for security.

Uses found:
- `FileUtils.java:498` is MD5 in `md5Sum`. Its callers use it for options/input hash keys (cache) and the xapk temp directory name. This is not security-relevant.
- `CertificateManager.java:158` is `getThumbPrint(type)`, called with "MD5" (line 83) and "SHA-1" (line 84). It shows certificate fingerprints in the GUI. This is informational only and does not verify trust. Because the call is a single line with a variable algorithm, I report it once per algorithm.

```json
{"claims": [
{"component": "", "file": "jadx-core/src/main/java/jadx/core/utils/files/FileUtils.java", "lines": [498, 498], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [158, 158], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [158, 158], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"}
]}
```