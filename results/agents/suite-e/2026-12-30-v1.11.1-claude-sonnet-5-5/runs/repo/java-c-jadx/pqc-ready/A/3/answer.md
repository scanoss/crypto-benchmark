No, the repository isn't ready for post-quantum cryptography. It has no post-quantum algorithms. It does handle RSA and DSA public keys, which a quantum computer breaks. This is jadx, a decompiler. The only cryptography I found is in `CertificateManager.java`, which reads and shows APK signing certificates. It never signs, verifies, encrypts or generates keys of its own.

I searched the Java sources with a pattern covering the common JCA classes and algorithm names. Only `CertificateManager.java` and its test matched. I read `CertificateManager.java` lines 35–124 closely. I only read the search matches for the test file and the rest of the project. I did not read that file's remaining lines (1–34 and 125 onward), so a call there could be missing. That includes the `getThumbPrint` method, which sits around line 156.

Uses of public-key cryptography:
- **Certificate parsing, lines 41–42:** `CertificateFactory.getInstance(...)` and `generateCertificates` parse X.509 certificates. These certificates hold public keys and signatures that a quantum computer can break. The call doesn't fix an algorithm, so I recorded it as unknown.
- **Public key extraction, line 93:** `x509cert.getPublicKey()` gets the certificate's public key. Its type isn't fixed here, so I recorded it as unknown.
- **RSA public key, line 104:** the code reads the RSA modulus and exponent from the certificate's public key. RSA is breakable by Shor's algorithm.
- **DSA public key, line 117:** the code reads the DSA public key value. DSA is also breakable.

The hashes at lines 83–85 (MD5, SHA-1, SHA-256) are not public-key cryptography, so they are not listed. The test file only checks output strings, so it makes no cryptographic calls.

```json
{"claims": [
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [41, 42], "algorithm": "unknown", "what": "certificate", "verdict": ""},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [93, 93], "algorithm": "unknown", "what": "key", "verdict": ""},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [104, 104], "algorithm": "RSA", "what": "key", "verdict": ""},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [117, 117], "algorithm": "DSA", "what": "key", "verdict": ""}
]}
```