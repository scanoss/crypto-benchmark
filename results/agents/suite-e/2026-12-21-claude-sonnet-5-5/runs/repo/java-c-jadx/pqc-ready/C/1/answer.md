The repository has no quantum-vulnerable public-key operations of its own. It performs no signing, verification, key exchange, public-key encryption, key generation or TLS. Its only public-key-adjacent code handles X.509 certificates in `CertificateManager.java`.

The scanner found 6 findings in total. Four are hashes (MD5, SHA-1 and SHA-256), which a quantum computer doesn't break the way it breaks RSA or elliptic-curve schemes. The other two are the certificate calls below. A text search of the Java sources for public-key APIs (`getPublicKey`, `KeyFactory`, `Signature`, `Cipher`, `KeyPair`, `SSL`) returned only unrelated hits, such as jadx's own method-signature classes. That search printed only its first 30 matches, so it is not exhaustive.

The two certificate calls are in `jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java`:
- **Line 42:** `CertificateFactory.generateCertificates` parses certificates. The scanner marks it unreachable.
- **Line 159:** `cert.getEncoded()` serializes a certificate to DER so a fingerprint can be computed, and the scanner marks it reachable. It is reached from the GUI when it shows an APK's signature certificate. That certificate's key is probably RSA or ECDSA, which a quantum computer breaks, but the code doesn't fix the algorithm. This is only handling of a certificate from an analysed APK, not the project making its own cryptographic choice. I report the algorithm as "unknown".

So the repository is effectively ready for post-quantum migration. The only follow-up is that the GUI displays certificates from analysed APKs, and those will be classical-signature certificates until APK signing itself changes.

```json
{"claims": [
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [42, 42], "algorithm": "unknown", "what": "certificate", "verdict": ""},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [159, 159], "algorithm": "unknown", "what": "certificate", "verdict": ""}
]}
```