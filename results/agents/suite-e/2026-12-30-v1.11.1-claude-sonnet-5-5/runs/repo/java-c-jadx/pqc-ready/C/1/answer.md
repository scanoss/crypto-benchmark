The repository isn't ready for post-quantum cryptography, but its exposure is small. I found no key generation, encryption, key exchange or TLS. The only quantum-vulnerable public-key use is in jadx's code that verifies and displays APK signing certificates. The inventory scan and a search of the Java source back this up.

**Quantum-vulnerable public-key uses**
- `jadx-gui/.../treemodel/ApkSignatureNode.java:176` calls `ApkVerifier.verify()` from the apksig library. It verifies the APK signature. APK signing keys are normally RSA, DSA or ECDSA, all of which a quantum computer breaks. The call doesn't fix the algorithm, so I've listed it as "unknown".
- `jadx-gui/.../utils/CertificateManager.java:93` reads the public key from an X.509 certificate with `getPublicKey()`. It then checks whether the key is RSA or DSA.
- `CertificateManager.java:104` reads the RSA public key and displays its exponent and modulus.
- `CertificateManager.java:117` reads the DSA public key and displays its value.
- `CertificateManager.java:42` parses certificates with `CertificateFactory`. The scanner marks this call unreachable, so I didn't list it as a claim.

**Not affected**
- The MD5, SHA-1 and SHA-256 hashes in `FileUtils.java:498` and `CertificateManager.java:158` are not public-key cryptography.
- SHA-256 isn't broken by a quantum computer. MD5 and SHA-1 are weak by today's standards regardless.
- Those hashes are used for input hashing and certificate fingerprints.

**Migration note**
The risk comes from verifying signatures that other parties made, such as APK signers. The project doesn't create keys or signatures of its own. Moving to post-quantum algorithms would mean waiting for apksig and the Android signing ecosystem to support them. The project also has no crypto agility, because the RSA and DSA types are hard-coded in `CertificateManager`.

```json
{"claims": [
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/treemodel/ApkSignatureNode.java", "lines": [176, 176], "algorithm": "unknown", "what": "signature", "verdict": ""},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [93, 93], "algorithm": "unknown", "what": "key", "verdict": ""},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [104, 104], "algorithm": "RSA", "what": "key", "verdict": ""},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [117, 117], "algorithm": "DSA", "what": "key", "verdict": ""}
]}
```