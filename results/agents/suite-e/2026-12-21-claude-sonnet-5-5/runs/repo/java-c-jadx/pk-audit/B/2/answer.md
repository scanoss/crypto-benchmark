**Findings.** The inventory shows no key exchange, no signature operations and no public-key key generation. The only public-key-related uses are two certificate handling calls. The rest are hashes. The inventory flags nothing as P-384, RSA-3072, ML-KEM or ML-DSA, and nothing as any other public-key algorithm.

- **Certificates:**
  - `CertificateManager.java:42` parses certificates with `generateCertificates`. The scanner marks it unreachable. The call does not fix an algorithm, so I report it as "unknown".
  - `CertificateManager.java:159` serializes a certificate with `getEncoded()`. It is reachable and also leaves the algorithm as "unknown".
- **Hashes:** MD5 at `FileUtils.java:498`, and MD5, SHA-1 and SHA-256 at `CertificateManager.java:158`. These are not public-key algorithms, so they fall outside your rule. I mark them "allowed" and note that MD5 and SHA-1 are weak as hashes. The three at line 158 come from one call, `MessageDigest.getInstance(type)`, which the scanner expanded into one finding per algorithm.

The two certificate claims are marked "allowed" because no public-key algorithm is visible to flag. This is a limit of the static scan, not a finding that the certificates use an approved algorithm.

**Plan (nothing changed yet):**
1. Check which key types the certificates in `CertificateManager` can carry, for example by reading `cert.getPublicKey().getAlgorithm()` at runtime. The static scan can't tell.
2. If RSA keys under 3072 bits or EC keys other than P-384 appear, flag them and plan a replacement or a hybrid ML-DSA approach.
3. Optionally replace the MD5 and SHA-1 fingerprints with SHA-256. This is a hygiene change and has no effect on PQC migration.

```json
{"claims": [
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [42, 42], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [159, 159], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"},
{"component": "", "file": "jadx-core/src/main/java/jadx/core/utils/files/FileUtils.java", "lines": [498, 498], "algorithm": "MD5", "what": "hash", "verdict": "allowed"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [158, 158], "algorithm": "MD5", "what": "hash", "verdict": "allowed"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [158, 158], "algorithm": "SHA-1", "what": "hash", "verdict": "allowed"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [158, 158], "algorithm": "SHA-256", "what": "hash", "verdict": "allowed"}
]}
```