The repository is not ready for post-quantum cryptography, but it has little to migrate. Its quantum-vulnerable public-key use is limited to reading and verifying APK signing certificates in jadx-gui. It generates no keys and does no key exchange, TLS or SSH. It also has no post-quantum algorithms.

I found three uses:

- **Certificate parsing:** `CertificateManager.java` line 41 parses X.509 certificates with `CertificateFactory`. These certificates can carry RSA or DSA keys, so the parsing is tied to quantum-vulnerable key types.
- **APK signature verification:** `ApkSignatureNode.java` line 176 calls `ApkVerifier.verify()`. It verifies an APK's signature against the certificate's public key, which is typically RSA, DSA or ECDSA. The algorithm isn't fixed in this code, so I marked it "unknown".
- **Public-key inspection:** `CertificateManager.java` lines 104–111 read an RSA certificate's public key (exponent and modulus). Lines 117–120 do the same for a DSA key. This only displays key fields and does no cryptographic operation, so I'm unsure it counts as a use under your definition. I included both because the key is parsed out of the certificate.

I did not report the MD5, SHA-1 and SHA-256 certificate fingerprints. Those are hashes, not public-key cryptography. The test file `CertificateManagerTest.java` only checks the displayed output of this code.

```json
{"claims": [
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [41, 42], "algorithm": "unknown", "what": "certificate", "verdict": ""},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/treemodel/ApkSignatureNode.java", "lines": [176, 176], "algorithm": "unknown", "what": "signature", "verdict": ""},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [104, 111], "algorithm": "RSA", "what": "key", "verdict": ""},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [117, 120], "algorithm": "DSA", "what": "key", "verdict": ""}
]}
```