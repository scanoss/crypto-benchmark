I can't call the repository post-quantum ready or not ready from this inventory. It found only a few uses of public-key cryptography, and the scanner doesn't record which algorithm they use. This is jadx, which reads APK signatures and certificates, so those uses depend on the keys in the files it inspects, not on keys the project chooses.

The inventory has 7 findings in 3 files. These are the uses of public-key cryptography that a quantum computer breaks:

- **APK signature verification** (`jadx-gui/src/main/java/jadx/gui/treemodel/ApkSignatureNode.java`, line 176): `ApkVerifier.verify()` checks an APK's signature. APK signatures are normally RSA, ECDSA or DSA, and all three are quantum-vulnerable. The scanner does not name the algorithm, so I list it as "unknown".
- **Certificate encoding** (`jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java`, line 159): `cert.getEncoded()` serializes an X.509 certificate. The certificate's public key is probably RSA or EC, but the code doesn't fix which. The code only reads the certificate and hashes its encoding, so it doesn't sign or verify with that key itself.
- **Certificate parsing** (`jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java`, line 42): `cf.generateCertificates(in)` parses certificates. The scanner marks it unreachable. It is the same kind of use, and I list it as a lower-confidence claim.

The other four findings are not public-key cryptography. They are MD5, SHA-1 and SHA-256 hashes, in `FileUtils.java` line 498 and `CertificateManager.java` line 158. Hashes are not broken by Shor's algorithm. MD5 and SHA-1 are weak for classical reasons and are worth replacing separately.

The project does no key generation, key exchange or public-key encryption of its own. Its quantum exposure is limited to reading and verifying the classical signatures and certificates in the files it inspects.

```json
{"claims": [
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/treemodel/ApkSignatureNode.java", "lines": [176, 176], "algorithm": "unknown", "what": "signature", "verdict": ""},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [159, 159], "algorithm": "unknown", "what": "certificate", "verdict": ""},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [42, 42], "algorithm": "unknown", "what": "certificate", "verdict": ""}
]}
```