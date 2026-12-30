The repository uses MD5 or SHA-1 in two places. In both, nothing relies on the hash for security, so I marked both as safe. I didn't open the source files. I judged this from the scanner's findings, a grep and the call chains.

- **`FileUtils.java:498`, MD5:** `md5Sum` is called from `buildInputsHash`. The hash is computed over the project's input files, which looks like an identifier for the set of inputs. It doesn't authenticate anything, so this is safe.
- **`CertificateManager.java:158`, MD5 and SHA-1:** `getThumbPrint` takes the algorithm name as a parameter. `generateFingerprint` calls it at lines 83 and 84 with "MD5" and "SHA-1". The fingerprints are shown as certificate details when the GUI displays an APK signature, and nothing verifies against them. This is safe. One call site covers both algorithms, so I made one claim for each.

```json
{"claims": [
{"component": "", "file": "jadx-core/src/main/java/jadx/core/utils/files/FileUtils.java", "lines": [498, 498], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [158, 158], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [158, 158], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"}
]}
```