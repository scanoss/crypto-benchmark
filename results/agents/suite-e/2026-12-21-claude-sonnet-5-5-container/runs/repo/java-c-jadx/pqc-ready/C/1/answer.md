This repository has almost no quantum-vulnerable cryptography. The inventory found no signing, key exchange, public-key encryption or key generation. It found only certificate handling in `CertificateManager.java`, and I'd call the repository largely ready.

The inventory reported six findings in two files. My own search of the Java sources for RSA, DSA, EC, `KeyFactory`, `Signature`, `KeyPair`, `Cipher` and SSL turned up only unrelated matches. The output was capped at 40 lines, so that search was not exhaustive.

Two uses touch public-key material, because they handle X.509 certificates:
- **`jadx-gui/.../CertificateManager.java`, line 42:** `cf.generateCertificates(in)` parses certificates. The scanner marks it unreachable. The call doesn't fix an algorithm, but the certificates it parses (APK signing certificates) will usually carry RSA or ECDSA keys and signatures.
- **`jadx-gui/.../CertificateManager.java`, line 159:** `cert.getEncoded()` serializes a certificate to DER so it can be fingerprinted. The scanner marks it reachable, and it also fixes no algorithm.

Neither call performs a public-key operation itself. The project only reads and displays certificates, and doesn't sign, verify, generate keys or run a key exchange. A quantum computer would break the certificates' keys, but that isn't an operation this code performs.

The hash uses are not broken by a quantum computer, so I left them out of the claims. They are MD5 in `FileUtils.java` line 498, and MD5, SHA-1 and SHA-256 in `CertificateManager.java` line 158. MD5 and SHA-1 are weak against classical attacks and worth replacing anyway.

```json
{"claims": [
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [42, 42], "algorithm": "unknown", "what": "certificate", "verdict": ""},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [159, 159], "algorithm": "unknown", "what": "certificate", "verdict": ""}
]}
```