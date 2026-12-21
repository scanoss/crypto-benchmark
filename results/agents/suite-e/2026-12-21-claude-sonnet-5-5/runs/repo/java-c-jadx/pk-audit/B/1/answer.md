I found no key exchange and no signature operations in this project. The inventory has six findings, and only two of them are certificate uses. Both are in `CertificateManager.java`, in `jadx-gui`.

**Certificates**
- **Line 42:** `cf.generateCertificates(in)` parses certificates. The scanner marks it unreachable. The call doesn't fix a public-key algorithm, because the key type comes from whatever certificate is loaded. I marked it **allowed**, since nothing in the code names a non-approved algorithm. This is a judgment call, and the real key types can't be known statically.
- **Line 159:** `cert.getEncoded()` serializes a certificate to DER. It is reachable and is used to compute fingerprints in `ApkSignatureNode.writeCertificate`. It also doesn't fix an algorithm, so I marked it **allowed** on the same basis.

**Not claimed**
- The hash calls are not public-key algorithms, so your rule doesn't cover them. They are MD5 at `FileUtils.java:498` and MD5, SHA-1 and SHA-256 at `CertificateManager.java:158`.
- The calls at `CertificateManager.java:158` take the algorithm name from a variable. MD5 and SHA-1 are weak for fingerprints, but they are not a post-quantum migration issue.

**Plan (nothing changed yet)**
1. Confirm which key types the APK signing certificates use. Parsing and fingerprinting are algorithm-agnostic, so RSA or EC keys in the loaded certificates would be the only exposure. Those certificates are user input, not project code.
2. If you want a stricter policy, add a check after parsing that reads `cert.getPublicKey().getAlgorithm()` and key size. It would warn on anything other than P-384, RSA-3072, ML-KEM or ML-DSA. This is a display-only warning, because the tool has to read arbitrary APKs.
3. Optionally, drop MD5 and SHA-1 from the fingerprint list, or label them as legacy.
4. Re-run the inventory to confirm nothing new appears.

```json
{"claims": [
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [42, 42], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [159, 159], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"}
]}
```