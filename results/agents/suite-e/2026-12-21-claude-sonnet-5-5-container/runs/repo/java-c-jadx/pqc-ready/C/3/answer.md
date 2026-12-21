**Short answer:** The repository has no real public-key cryptography of its own, only code that reads and displays certificates. It has no key generation, signing, verifying, key exchange or encryption. Some of what it reads is quantum-vulnerable, but it does nothing that needs migrating.

The scanner found only 6 uses in total, all in `CertificateManager.java`, and my grep of the Java sources found nothing else. The rest are MD5, SHA-1 and SHA-256 certificate fingerprints, and none of those are public-key algorithms. I did not read the whole of `CertificateManager.java`, and I did not open the test file (`CertificateManagerTest.java`), which only checks the displayed output.

Quantum-vulnerable public-key material appears in three places:

- **Certificate parsing, line 42:** `CertificateFactory.generateCertificates` parses X.509 certificates from an APK signature. The scanner marks this call as unreachable, so the application may never run it. The certificates it would parse typically carry RSA or DSA keys and signatures.
- **RSA public key, lines 104–111:** `generateRSAPublicKey` reads the RSA public key from the certificate (algorithm name, exponent and modulus) and formats it as text. It performs no cryptographic operation.
- **DSA public key, lines 117–120:** `generateDSAPublicKey` does the same for a DSA public key, reading its algorithm name and Y value.

I did not list the reads of the certificate's signature algorithm name (lines 75–76) or its public key (line 93). They return only names and values, not a use of RSA or DSA.

The `getEncoded` call on line 159 is a certificate use and is reachable, but it only produces the bytes that get hashed for the fingerprint. I did not claim it.

```json
{"claims": [
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [41, 42], "algorithm": "unknown", "what": "certificate", "verdict": ""},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [104, 111], "algorithm": "RSA", "what": "key", "verdict": ""},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [117, 120], "algorithm": "DSA", "what": "key", "verdict": ""}
]}
```