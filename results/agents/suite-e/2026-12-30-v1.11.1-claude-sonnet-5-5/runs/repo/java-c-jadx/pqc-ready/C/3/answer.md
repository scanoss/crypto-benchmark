No. The repository isn't ready for post-quantum cryptography, though its exposure is small. The scanner found 7 uses of cryptography in the project's own code. I didn't open the source files, so this rests on the scanner's findings alone. Three of the seven involve public-key cryptography that a quantum computer breaks:

- **`jadx-gui/src/main/java/jadx/gui/treemodel/ApkSignatureNode.java:176`**: `ApkVerifier.verify()` checks the signatures on an APK. These are public-key signatures, normally RSA, ECDSA or DSA, so Shor's algorithm breaks them. The call doesn't fix the algorithm, so I've listed it as "unknown". The scanner marks it reachable.
- **`jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java:42`**: `CertificateFactory.generateCertificates` parses X.509 certificates. These carry public keys that a quantum computer breaks. The scanner marks this call unreachable.
- **`jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java:159`**: `cert.getEncoded()` serializes a certificate for fingerprinting. It's reachable. It only encodes the certificate and doesn't sign or verify anything, so it's the weakest of the three.

The other four findings are hashes, which a quantum computer doesn't break outright:
- MD5 at `FileUtils.java:498`.
- MD5, SHA-1 and SHA-256 at `CertificateManager.java:158`.

MD5 and SHA-1 are already weak against classical attacks, but that is a separate problem from post-quantum migration.

The project does not generate keys, encrypt, or do key exchange or TLS itself. It only reads and verifies other people's APK signatures and certificates, so there's nothing of its own to migrate. Whether verification can handle post-quantum signatures depends on the apksig library.

```json
{"claims": [
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/treemodel/ApkSignatureNode.java", "lines": [176, 176], "algorithm": "unknown", "what": "signature", "verdict": ""},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [42, 42], "algorithm": "unknown", "what": "certificate", "verdict": ""},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [159, 159], "algorithm": "unknown", "what": "certificate", "verdict": ""}
]}
```