Not ready in the sense that it has quantum-vulnerable public-key operations, but there are very few. The inventory has 7 findings, all in the project's own code. Two of them are quantum-vulnerable public-key uses, both tied to APK signing and certificates:

1. `jadx-gui/src/main/java/jadx/gui/treemodel/ApkSignatureNode.java`, line 176. `ApkVerifier.verify()` from apksig verifies APK signatures. APK signatures are normally RSA, ECDSA or DSA, and Shor's algorithm breaks all three. The scanner doesn't report which algorithm is used, so I've marked it "unknown".
2. `jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java`, line 42. `CertificateFactory.generateCertificates` parses X.509 certificates, which carry public keys that are normally RSA or ECDSA. The scanner marks this call unreachable.

Two other findings are certificate handling, not a quantum-vulnerable operation in themselves:
- `CertificateManager.java`, line 159, `cert.getEncoded()` only serializes a certificate to DER bytes. I haven't claimed it.
- Hash findings: MD5, SHA-1 and SHA-256 are used for fingerprints in `FileUtils.java` line 498 and `CertificateManager.java` line 158. Hashes aren't broken by a quantum computer in the way public-key schemes are, so I excluded them. MD5 and SHA-1 are weak for classical reasons.

I found no key generation, key exchange or public-key encryption. There is no post-quantum algorithm in use either. The risk is limited to verifying and parsing APK certificates and signatures.

```json
{"claims": [
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/treemodel/ApkSignatureNode.java", "lines": [176, 176], "algorithm": "unknown", "what": "signature", "verdict": ""},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [42, 42], "algorithm": "unknown", "what": "certificate", "verdict": ""}
]}
```