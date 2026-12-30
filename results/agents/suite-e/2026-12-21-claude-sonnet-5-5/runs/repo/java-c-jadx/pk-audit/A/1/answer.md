I found no key exchange and no signature creation or verification in this repository. The only public-key-related code is in `jadx-gui/.../CertificateManager.java`, where jadx displays the details of APK signing certificates. I changed nothing. The plan is below.

**Inventory**
- **Certificate parsing (line 41–42):** `CertificateFactory.getInstance("X.509")` followed by `generateCertificates`. The call does not fix a public-key algorithm, so I marked it **allowed**.
- **RSA public key (lines 93 and 104):** `x509cert.getPublicKey()` and the cast to `RSAPublicKey`. The code reads whatever modulus size the certificate has and never pins RSA-3072, so I marked it **flagged**.
- **DSA public key (lines 93 and 117):** the same calls, cast to `DSAPublicKey`. DSA is not on the allowed list, so I marked it **flagged**.
- **Signature algorithm name and OID (lines 75–76):** the code only prints `getSigAlgName` and `getSigAlgOID`. These are not signature operations, so I did not report them.
- **Hashes (line 158 and `FileUtils.java:498`):** MD5, SHA-1 and SHA-256 certificate fingerprints, and an MD5 hash in `FileUtils`. These are hashes, not public-key algorithms, so I left them out of the claims.

**Plan (no changes made yet)**
1. Treat this as a display-only use. jadx never generates keys, signs, verifies or negotiates a key exchange, so nothing needs replacing with ML-KEM or ML-DSA.
2. Keep RSA and DSA support, because jadx has to show the certificates of existing APKs. Add handling for EC keys and for ML-DSA once the JDK supports them.
3. Show a warning in the GUI when a certificate's key is not P-384, RSA-3072, ML-KEM or ML-DSA.
4. Add tests with RSA, DSA, EC and ML-DSA certificates.

```json
{"claims": [
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [41, 42], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [104, 104], "algorithm": "RSA", "what": "key", "verdict": "flagged"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [117, 117], "algorithm": "DSA", "what": "key", "verdict": "flagged"}
]}
```