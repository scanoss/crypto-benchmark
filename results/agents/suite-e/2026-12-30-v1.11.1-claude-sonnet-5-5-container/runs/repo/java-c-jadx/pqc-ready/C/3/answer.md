The repository is not ready for post-quantum cryptography, though its exposure is small. Jadx only reads and checks other people's APK signatures and certificates. It never generates keys, signs, encrypts, or does key exchange. I found four places that touch quantum-vulnerable public-key material:

- **APK signature verification** (`ApkSignatureNode.java:176`): `ApkVerifier.verify()` checks an APK's signature. The APK decides the algorithm, which is typically RSA, ECDSA or DSA, so I recorded it as "unknown".
- **Certificate parsing** (`CertificateManager.java:41–42`): `CertificateFactory.getInstance` and `generateCertificates` parse X.509 certificates. The inventory marks this one unreachable.
- **Public key extraction** (`CertificateManager.java:93`): `x509cert.getPublicKey()` pulls the key out of the certificate. Lines 104 and 117 cast it to `RSAPublicKey` and `DSAPublicKey` to display its parameters. Both algorithms are broken by a quantum computer.
- **Certificate encoding** (`CertificateManager.java:159`): `cert.getEncoded()` serializes the certificate to DER for fingerprinting.

The MD5, SHA-1 and SHA-256 hashes (`FileUtils.java:498` and `CertificateManager.java:158`) are not public-key cryptography. I left them out. MD5 and SHA-1 are weak for classical reasons, but they aren't in scope here.

I only ran the inventory and one grep for key and signature APIs. I did not read the files in full.

```json
{"claims": [
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/treemodel/ApkSignatureNode.java", "lines": [176, 176], "algorithm": "unknown", "what": "signature", "verdict": ""},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [41, 42], "algorithm": "unknown", "what": "certificate", "verdict": ""},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [93, 93], "algorithm": "unknown", "what": "key", "verdict": ""},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [104, 104], "algorithm": "RSA", "what": "key", "verdict": ""},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [117, 117], "algorithm": "DSA", "what": "key", "verdict": ""},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [159, 159], "algorithm": "unknown", "what": "certificate", "verdict": ""}
]}
```