I can't confirm that this repository is ready for post-quantum cryptography. The inventory shows no direct use of a quantum-breakable algorithm, but it does show two certificate calls that handle public-key material.

**Certificate calls (algorithm not fixed):**
- `jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java`, line 42, `CertificateFactory.generateCertificates`. This parses X.509 certificates, probably from APK signatures. The inventory marks it unreachable from the application's entry points.
- `jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java`, line 159, `cert.getEncoded()`. This serializes a certificate to DER. It is reachable, through `ApkSignatureNode.writeCertificate`.

Certificates normally carry RSA, DSA or EC keys and signatures, and a quantum computer breaks all three. The code doesn't choose the algorithm. The certificate being read decides it. I have reported both calls with algorithm "unknown", and they are the only places the code touches public-key material.

**Not counted:** The project has no calls that generate keys, sign, verify, encrypt, decrypt or agree keys, and no TLS or SSH setup. The other findings are hashes: MD5 in `FileUtils.java:498` and MD5, SHA-1 and SHA-256 in `CertificateManager.java:158`. They are used for fingerprints and checksums. Hashes aren't public-key cryptography, so I left them out. MD5 and SHA-1 are weak today, but for classical reasons, not quantum ones.

The inventory lists only six findings for the project's own code, so it contains very little cryptography. Migration work is small. The main thing to check is which certificate algorithms the APK-signature display has to handle.

```json
{"claims": [
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [42, 42], "algorithm": "unknown", "what": "certificate", "verdict": ""},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [159, 159], "algorithm": "unknown", "what": "certificate", "verdict": ""}
]}
```