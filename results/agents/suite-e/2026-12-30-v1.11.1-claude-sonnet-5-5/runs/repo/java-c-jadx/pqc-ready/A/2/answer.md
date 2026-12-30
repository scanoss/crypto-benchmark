The repository is not ready for post-quantum cryptography, but its exposure is small. jadx is a decompiler, and it uses no public-key cryptography of its own. It only reads and checks other people's certificates and APK signatures. I found three places where quantum-vulnerable public-key algorithms are handled. I found no key generation, no key exchange, no TLS or SSH, and no `Cipher` use.

- **Certificate parsing:** `CertificateManager.java:41-42` parses X.509 certificates with `CertificateFactory`. The public keys in those certificates are normally RSA, DSA or EC, so this is where quantum-vulnerable keys enter the code.
- **RSA key inspection:** `CertificateManager.java:104-111` reads the modulus and exponent of an RSA public key for display. It performs no operation with the key.
- **DSA key inspection:** `CertificateManager.java:117-120` reads the DSA public key value for display. It also performs no operation with the key.
- **APK signature verification:** `ApkSignatureNode.java:174-176` verifies APK signatures through the `ApkVerifier` library. The algorithm isn't fixed in this code. APK signatures are typically RSA, ECDSA or DSA, so I recorded it as unknown.

Two other things are not quantum-vulnerable public-key uses. The SHA-256 certificate fingerprint at `CertificateManager.java:158` is a hash, and only its weak MD5 and SHA-1 variants are a separate concern. `FileUtils.java:498` also uses MD5, which is a hash too.

I didn't list the `getSigAlgName` and `getSigAlgOID` calls at lines 75-76, because they only read the signature algorithm name. I didn't list the `instanceof` checks at lines 94 and 97 either, because they are type checks.

```json
{"claims": [
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [41, 42], "algorithm": "unknown", "what": "certificate", "verdict": ""},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [104, 111], "algorithm": "RSA", "what": "key", "verdict": ""},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [117, 120], "algorithm": "DSA", "what": "key", "verdict": ""},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/treemodel/ApkSignatureNode.java", "lines": [174, 176], "algorithm": "unknown", "what": "signature", "verdict": ""}
]}
```