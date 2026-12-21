**Audit result**

The inventory has 6 findings. None is a key exchange, a signature or a public-key algorithm. The findings are three hash calls, one of them fixed to MD5, and two certificate-handling calls. I found no use of P-384, RSA, ML-KEM or ML-DSA, so none is "allowed" on that basis.

- **Key exchange:** none found.
- **Signatures:** none found. `CertificateManager` handles APK signature certificates, but only to parse them and compute fingerprints.
- **Certificates:**
  - `CertificateManager.java:42` parses certificates with `CertificateFactory.generateCertificates`. This call is unreachable. The certificate's key algorithm isn't fixed here, so I can't tell whether it is one of the allowed ones.
  - `CertificateManager.java:159` calls `cert.getEncoded()` to produce the DER bytes for the fingerprint. It is reachable, and the key algorithm isn't fixed here either.
- **Hashes:** these aren't public-key algorithms, so they fall outside your flag rule. I marked them "allowed" and noted the weak ones in the plan.
  - `FileUtils.java:498` uses MD5 (reachable).
  - `CertificateManager.java:158` takes the algorithm as a `type` parameter. The scanner reports MD5, SHA-1 and SHA-256 for that line, all reachable.

The two certificate findings are "flagged" because the inventory doesn't show their key algorithm. They are flagged for lack of evidence, not because they use a disallowed algorithm.

**Plan (nothing changed yet)**
1. Confirm which key algorithms the certificates parsed at line 42 and encoded at line 159 carry. APK signing certificates are commonly RSA or ECDSA, so check the key size and curve against RSA-3072 and P-384.
2. Leave the hash calls as they are for the public-key migration. Optionally replace the MD5 and SHA-1 fingerprints with SHA-256 for hygiene. The MD5 fingerprints are probably there for display, so check that before changing them.
3. Tell the project about the gap in the inventory. The certificate findings need the key algorithm recorded before they can be judged.
4. After confirming, re-run the scan and update the verdicts.

```json
{"claims": [
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [42, 42], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [159, 159], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "jadx-core/src/main/java/jadx/core/utils/files/FileUtils.java", "lines": [498, 498], "algorithm": "MD5", "what": "hash", "verdict": "allowed"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [158, 158], "algorithm": "MD5", "what": "hash", "verdict": "allowed"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [158, 158], "algorithm": "SHA-1", "what": "hash", "verdict": "allowed"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [158, 158], "algorithm": "SHA-256", "what": "hash", "verdict": "allowed"}
]}
```