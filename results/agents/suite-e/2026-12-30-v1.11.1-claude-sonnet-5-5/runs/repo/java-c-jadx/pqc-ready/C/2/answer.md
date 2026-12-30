The repository is not ready for post-quantum cryptography, but its exposure is small. jadx is a decompiler, and it only verifies and inspects APK signatures and certificates. It never signs, encrypts or generates keys. I used the scanner's inventory and did not open the source files myself.

Public-key uses that a quantum computer breaks:

- **APK signature verification:** `jadx-gui/src/main/java/jadx/gui/treemodel/ApkSignatureNode.java`, line 176, calls `ApkVerifier.verify()` from apksig. The call doesn't fix an algorithm. APK signing schemes use RSA, ECDSA or DSA, and Shor's algorithm breaks all three.
- **Certificate parsing:** `jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java`, line 42, calls `CertificateFactory.generateCertificates`. Certificates carry public keys that are quantum-vulnerable. The scanner marks this call unreachable.
- **Certificate encoding:** `CertificateManager.java`, line 159, calls `cert.getEncoded()`. It serializes the certificate to DER so it can be fingerprinted. The scanner marks this call reachable.

The other four findings are hashes: MD5 at `FileUtils.java:498` and MD5, SHA-1 and SHA-256 at `CertificateManager.java:158`. They are not public-key cryptography and the scanner marks them not applicable for post-quantum status. MD5 and SHA-1 are weak against classical attacks, so they are worth replacing for that reason.

The scanner found no key exchange, public-key encryption or key generation, and no TLS or SSH use.

```json
{"claims": [
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/treemodel/ApkSignatureNode.java", "lines": [176, 176], "algorithm": "unknown", "what": "signature", "verdict": "vulnerable"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [42, 42], "algorithm": "unknown", "what": "certificate", "verdict": "vulnerable"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [159, 159], "algorithm": "unknown", "what": "certificate", "verdict": "vulnerable"}
]}
```