The repository is not ready for post-quantum cryptography. The scanner found only two uses of quantum-vulnerable public-key cryptography, and both are in the GUI module. I did not find any post-quantum algorithms.

1. **APK signature verification:** `ApkSignatureNode.java:176` calls `verifier.verify()` from the apksig library. This checks APK signing signatures, which are RSA, DSA or ECDSA depending on the APK. The call does not fix one algorithm, so I list it as "unknown".
2. **X.509 certificate parsing:** `CertificateManager.java:42` calls `cf.generateCertificates(in)`. The scanner marks it unreachable. The certificates it parses carry RSA or DSA public keys, so I list it as "unknown".

`CertificateManager.java` also reads certificate public keys at lines 93–117, casting them to `RSAPublicKey` and `DSAPublicKey` for display. I did not claim these because they only read key fields and do not run a cryptographic operation.

The other findings are hashes: MD5, SHA-1 and SHA-256 in `FileUtils.java:498` and `CertificateManager.java:158-159`. Hashes are not broken by Shor's algorithm, which is the quantum attack on public-key cryptography. MD5 and SHA-1 are weak for other reasons.

```json
{"claims": [
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/treemodel/ApkSignatureNode.java", "lines": [176, 176], "algorithm": "unknown", "what": "signature", "verdict": "quantum-vulnerable"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [42, 42], "algorithm": "unknown", "what": "certificate", "verdict": "quantum-vulnerable"}
]}
```