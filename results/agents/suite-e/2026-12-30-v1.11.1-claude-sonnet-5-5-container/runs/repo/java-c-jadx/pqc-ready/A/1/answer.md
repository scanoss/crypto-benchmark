The repository is not ready for post-quantum cryptography, but the exposure is small. I found two uses of quantum-breakable public-key cryptography. Both are in jadx-gui, and both only read and display data from APK files that jadx opens. Neither one protects the project's own data.

1. **APK signature verification.** `jadx-gui/src/main/java/jadx/gui/treemodel/ApkSignatureNode.java`, lines 174–176, calls `ApkVerifier.verify()` from apksig. It verifies the APK's v1, v2, v3 and v3.1 signatures. Those are normally RSA, ECDSA or DSA, so I recorded the algorithm as "unknown" because the call doesn't name one.
2. **Certificate parsing.** `jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java`, lines 41–42, calls `CertificateFactory.getInstance` and `generateCertificates` to parse X.509 certificates. Their public keys are RSA or DSA, which is why I counted them. Lines 92–101 only check the key type and display RSA and DSA keys. They don't perform a cryptographic operation, so I didn't report them.

I did not report these:
- MD5, SHA-1 and SHA-256 hashing in `FileUtils.java` and `CertificateManager.java`. A quantum computer doesn't break hashes this way.
- Any key generation, signing, key agreement, TLS or SSH use. I found none in the Java source.

My search was a pattern search over the Java files, not a full read of the code. A crypto call that doesn't match those patterns could have been missed.

```json
{"claims": [
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/treemodel/ApkSignatureNode.java", "lines": [174, 176], "algorithm": "unknown", "what": "signature", "verdict": ""},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [41, 42], "algorithm": "unknown", "what": "certificate", "verdict": ""}
]}
```