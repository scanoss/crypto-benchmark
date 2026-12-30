**Inventory.** The project's own code has no key exchange and no signing or verification. Its only public-key-related uses are two certificate calls, both in `jadx-gui/.../CertificateManager.java`. The scanner found six findings in total, and I grepped the Java source for other uses of `Signature`, `KeyPairGenerator`, `KeyAgreement`, `Cipher`, `SSLContext` and `KeyFactory`. That turned up nothing else.

| Use | Lines | Verdict |
|---|---|---|
| `CertificateFactory.generateCertificates` parses X.509 certificates from an APK signature | 42 | allowed |
| `cert.getEncoded()` serializes the DER certificate for fingerprinting | 159 | allowed |

**Flags.**
- Neither certificate call fixes a public-key algorithm, because the algorithm depends on whatever certificate the user loads. I marked both "allowed" for that reason, and nothing was flagged.
- Lines 75, 93, 104 and 117 read the signature algorithm name and cast the public key to `RSAPublicKey` or `DSAPublicKey` to display its details. They don't generate, sign or verify anything, so I didn't count them as uses. If you want RSA and DSA flagged here, those lines are where it would apply. Any RSA key below 3072 bits, and all DSA keys, would be flagged.
- The MD5, SHA-1 and SHA-256 digests (`FileUtils.java:498` and `CertificateManager.java:158`) are hashes, not public-key algorithms, so they are outside this rule and I left them out of the claims. MD5 and SHA-1 are weak for fingerprinting, but that is a separate issue.

**Plan (nothing changed yet).**
1. Confirm that the certificate viewer only displays information and never validates trust. If that holds, no migration is needed.
2. Optionally add a UI warning when a displayed certificate uses RSA below 3072 bits, DSA, or a non-P-384 curve.
3. Separately, drop MD5 from fingerprints if compatibility allows.

```json
{"claims": [
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [42, 42], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [159, 159], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"}
]}
```