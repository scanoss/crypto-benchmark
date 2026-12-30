The repository is not ready for post-quantum cryptography, but its exposure is small. It has no post-quantum algorithms. It does no key generation, signing, encryption or key exchange of its own. It reads certificates and verifies APK signatures, and those uses involve quantum-vulnerable public-key algorithms.

I found three uses:

1. **Certificate parsing** (`CertificateManager.java`, line 41): `CertificateFactory.getInstance` parses X.509 certificates. The certificates' public keys and signatures are normally RSA, DSA or ECDSA, which a quantum computer breaks. The call itself fixes no algorithm, so I marked it "unknown".
2. **RSA public key** (`CertificateManager.java`, lines 103–114): `generateRSAPublicKey` reads the RSA public key (exponent and modulus) from a certificate for display. It only reads the key; it does not sign or encrypt.
3. **DSA public key** (`CertificateManager.java`, lines 116–123): `generateDSAPublicKey` reads the DSA public key from a certificate for display. It also only reads the key.
4. **APK signature verification** (`ApkSignatureNode.java`, line 176): `ApkVerifier.verify()` checks an APK's signature. The signing algorithm is whatever the APK uses, usually RSA, DSA or ECDSA, so I marked it "unknown".

The other crypto calls are hashes (MD5, SHA-1 and SHA-256 certificate fingerprints, and an MD5 call in `FileUtils.java`). A quantum computer does not break these in the way it breaks public-key algorithms, so I left them out.

The `instanceof RSAPublicKey` and `instanceof DSAPublicKey` checks in `generatePublicKey` and the test files only name algorithms. I did not count them as uses.

```json
{"claims": [
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [41, 42], "algorithm": "unknown", "what": "certificate", "verdict": ""},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [104, 104], "algorithm": "RSA", "what": "key", "verdict": ""},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [117, 117], "algorithm": "DSA", "what": "key", "verdict": ""},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/treemodel/ApkSignatureNode.java", "lines": [176, 176], "algorithm": "unknown", "what": "signature", "verdict": ""}
]}
```