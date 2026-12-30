The repository (jadx) is not ready for post-quantum cryptography, but it has very little public-key use. All of it is in the GUI's APK signature viewer, where the code reads and verifies signatures from APKs it opens. It doesn't generate keys, sign, encrypt or open TLS sessions of its own. I searched the Java sources with pattern greps, so a use that didn't match those patterns could be missing.

Quantum-vulnerable uses:
- **`CertificateManager.java:41-42`** parses X.509 certificates with `CertificateFactory`. The key inside is usually RSA, DSA or EC, so this is the entry point for quantum-vulnerable keys.
- **`CertificateManager.java:92-99`** reads the certificate's public key and branches on RSA or DSA. The RSA and DSA key formatting is at lines 103-125; I did not read that part. Both are broken by Shor's algorithm.
- **`ApkSignatureNode.java:174-176`** calls the `ApkVerifier` library (apksig) to verify APK signatures. These are typically RSA, DSA or ECDSA, but the call doesn't fix the algorithm, so I recorded it as unknown.

Not counted, because quantum computers don't break them in the same way:
- The MD5, SHA-1 and SHA-256 certificate fingerprints (`CertificateManager.java:156-158`).
- The MD5 digest in `FileUtils.java:498`.

Those hashes are weak or fine for other reasons, but they aren't public-key cryptography.

```json
{"claims": [
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [41, 42], "algorithm": "unknown", "what": "certificate", "verdict": ""},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [93, 99], "algorithm": "RSA", "what": "key", "verdict": ""},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/treemodel/ApkSignatureNode.java", "lines": [174, 176], "algorithm": "unknown", "what": "signature", "verdict": ""}
]}
```