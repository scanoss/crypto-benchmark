The repository does not use public-key cryptography in any way that signs, encrypts or agrees keys. I found no use of RSA, ECDSA, DH or any other quantum-breakable algorithm for protecting data. I checked with the crypto inventory and a source search for `KeyPair`, `KeyFactory`, `Signature`, `Cipher` and `KeyAgreement`.

The only quantum-relevant code is in `jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java`. It reads X.509 certificates, such as those in an APK's signature block, and shows their details in the GUI. It does not generate keys, sign, verify or encrypt. These are the calls that touch certificates or the public keys inside them:

- **Line 42:** `CertificateFactory.generateCertificates` parses certificates. The call doesn't fix an algorithm, and the inventory marks it unreachable.
- **Line 93:** `x509cert.getPublicKey()` pulls the public key out of the certificate. It tests for RSA or DSA, so these are the quantum-breakable key types the code handles.
- **Line 104:** `cert.getPublicKey()` is cast to `RSAPublicKey`, and the code prints the exponent and modulus.
- **Line 117:** `cert.getPublicKey()` is cast to `DSAPublicKey`, and the code prints the public value Y.
- **Line 159:** `cert.getEncoded()` serializes the certificate. It feeds a fingerprint hash, which is not a quantum risk.

The other hashing in the inventory is MD5, SHA-1 and SHA-256. Those are not broken by a quantum computer in the way RSA is, so I left them out.

Migration impact is low. Nothing here needs replacing with a post-quantum algorithm. The display code only needs to cope with certificates that carry post-quantum keys, because it currently shows nothing for any key type other than RSA or DSA. I'm treating the three key-reading calls as uses because they parse RSA/DSA public keys, but they are read-only inspection.

```json
{"claims": [
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [93, 93], "algorithm": "RSA", "what": "key", "verdict": ""},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [104, 104], "algorithm": "RSA", "what": "key", "verdict": ""},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [117, 117], "algorithm": "DSA", "what": "key", "verdict": ""},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [42, 42], "algorithm": "unknown", "what": "certificate", "verdict": ""}
]}
```