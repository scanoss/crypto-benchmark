The repository has no quantum-vulnerable public-key operations of its own. It only reads and displays certificates, so there is no key exchange, signing, encryption or key generation to migrate. This is a review of the code, not a full audit of every dependency. The scanner inventory has 6 findings in two files. The four hash findings (MD5, SHA-1 and SHA-256) are not public-key cryptography. I also searched the Java source for `KeyFactory`, `Signature`, `KeyPairGenerator` and `Cipher` and found no use of them.

The only public-key-related code is in `jadx-gui/.../utils/CertificateManager.java`, in the APK signature viewer:
- **Line 42:** `CertificateFactory.generateCertificates` parses certificates. The scanner marks this as unreachable. The certificate's key algorithm isn't fixed here.
- **Line 159:** `cert.getEncoded()` serializes a certificate to DER so a fingerprint can be computed. The fingerprint hash itself isn't quantum-vulnerable.
- **Lines 93 and 104:** `getPublicKey()` reads an RSA public key (modulus and exponent) from the certificate to display it. This is the only line that names RSA. It inspects a key and doesn't use it for any operation.
- **Line 117:** the same for a DSA public key.

The RSA and DSA inspection (lines 93–117) is display-only, and the scanner didn't flag it. I list it as the closest thing to a quantum-relevant use. I list the certificate parsing and serialization too, because the certificates they handle will usually carry RSA, DSA or ECDSA keys.

Migration impact is low. Nothing here needs replacing, but the viewer only recognizes RSA and DSA keys. It would show nothing for a certificate with a post-quantum or EC key.

```json
{"claims": [
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [104, 104], "algorithm": "RSA", "what": "key", "verdict": ""},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [117, 117], "algorithm": "DSA", "what": "key", "verdict": ""},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [42, 42], "algorithm": "unknown", "what": "certificate", "verdict": ""},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [159, 159], "algorithm": "unknown", "what": "certificate", "verdict": ""}
]}
```