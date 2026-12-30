I found two uses in scope: certificate parsing and APK signature verification. I read the code only and changed nothing.

**Inventory (key exchange, signatures, certificates)**
- **Key exchange:** I found none.
- **Certificates:** `CertificateManager.readCertificates` (line 41–42) parses X.509 certificates with `CertificateFactory`. The call doesn't fix a key algorithm, because the certificate's own content decides it. It only reads and displays certificate fields. Nothing is flagged.
- **Signatures:** `ApkSignatureNode` (line 176) calls `ApkVerifier.verify()` from the apksig library to verify APK signatures (v1 to v3.1). The call doesn't fix an algorithm either. The algorithm comes from the APK being inspected, not from a choice the project makes. Nothing is flagged.
- **Hashes:** MD5, SHA-1 and SHA-256 are used for certificate fingerprints and a file hash. They are not public-key algorithms, and you asked about key exchange, signatures and certificates, so I left them out.

**Flagged:** nothing. No call in the code names a public-key algorithm outside P-384, RSA-3072, ML-KEM or ML-DSA. Both uses are marked "allowed" because they don't fix an algorithm.

**Plan (nothing changed yet)**
1. Keep the two uses as they are. They only inspect third-party artifacts.
2. If you want the audit to cover inspected APKs, add a check on the algorithm names that `getSigAlgName()` reports, such as RSA below 3072 bits or ECDSA on P-256. Those names would be flagged only as display information.
3. Decide whether to also flag the MD5 and SHA-1 fingerprints. Today they are only shown to the user.

```json
{"claims": [
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [41, 42], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/treemodel/ApkSignatureNode.java", "lines": [176, 176], "algorithm": "unknown", "what": "signature", "verdict": "allowed"}
]}
```