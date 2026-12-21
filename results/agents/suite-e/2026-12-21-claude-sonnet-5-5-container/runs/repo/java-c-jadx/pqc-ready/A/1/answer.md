Not ready, but the exposure is small. In the Java source I found no key generation, signing, key exchange or encryption of its own. The only quantum-vulnerable public-key use is in jadx-gui's `CertificateManager`, which parses X.509 certificates (from APK signatures) and displays their RSA and DSA public-key details. The main limit on this answer is that I found these uses with keyword searches over the Java files, which is not a line-by-line read of the whole repo.

Quantum-vulnerable public-key uses:
- `jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java:41-42` parses X.509 certificates with `CertificateFactory`. The certificates' signatures and keys are RSA or DSA.
- `CertificateManager.java:103-111` reads an RSA public key (exponent and modulus) from the certificate.
- `CertificateManager.java:116-121` reads a DSA public key from the certificate.

At line 75 it also reads the certificate's signature algorithm name, but that is only displayed and performs no operation. It never verifies a signature.

The `MessageDigest` hashes (MD5, SHA-1, SHA-256 at `CertificateManager.java:158` and MD5 at `FileUtils.java:498`) are not public-key cryptography. I left them out because Shor's algorithm doesn't break them.

```json
{"claims": [
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [41, 42], "algorithm": "unknown", "what": "certificate", "verdict": "vulnerable"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [104, 111], "algorithm": "RSA", "what": "key", "verdict": "vulnerable"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [117, 120], "algorithm": "DSA", "what": "key", "verdict": "vulnerable"}
]}
```