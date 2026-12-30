Not ready in the sense of having nothing to migrate, but the exposure is small. jadx is a decompiler, so it doesn't run its own key exchange or encryption. It only parses and inspects certificates and verifies APK signatures. I found two quantum-vulnerable uses:

- `jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java:41-42` parses X.509 certificates with `CertificateFactory`. The certificates are typically RSA, DSA or EC.
- `jadx-gui/src/main/java/jadx/gui/treemodel/ApkSignatureNode.java:174-176` verifies APK signature schemes v1 to v3 using the apksig `ApkVerifier`. The algorithm depends on the APK, usually RSA, ECDSA or DSA, so I recorded it as unknown.

I found no key generation, signing, key agreement or TLS code in the project's own source. I did not read lines 93–120 of `CertificateManager.java`, which cast the certificate's public key to RSA and DSA key types. They are casts rather than operations, so I did not report them. The `MessageDigest` calls are hashes (`FileUtils.java:498` uses MD5, `CertificateManager.java:158` hashes a certificate thumbprint). Hashes are not broken by Shor's algorithm, so I left them out.

```json
{"claims": [
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [41, 42], "algorithm": "unknown", "what": "certificate", "verdict": "vulnerable"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/treemodel/ApkSignatureNode.java", "lines": [174, 176], "algorithm": "unknown", "what": "signature", "verdict": "vulnerable"}
]}
```