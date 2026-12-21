I found one cryptographic use in scope: X.509 certificate parsing in `CertificateManager`. The audit is read-only, and I haven't changed any files.

**Inventory**
- **Key exchange:** none found.
- **Signatures:** the code never signs or verifies. `generateSignature()` (lines 73–78) only prints the algorithm name and OID of an existing certificate.
- **Certificates:** `jadx-gui/.../CertificateManager.java:41-42` calls `CertificateFactory.getInstance("X.509")` and `generateCertificates(in)` to parse certificates from APK signature blocks. This call doesn't fix a public-key algorithm, so I marked it "allowed".
- **Public-key inspection:** `generatePublicKey()` (lines 92–101) checks whether a certificate's key is RSA or DSA and prints its parameters. It doesn't generate, use or choose a key. I didn't report it as a use, but it would show DSA and RSA keys of unknown size if the tool displayed them.
- **Hashes:** the code computes MD5, SHA-1 and SHA-256 certificate fingerprints (lines 83–85, via `MessageDigest` at line 158). It also computes an MD5 digest in `FileUtils.java:498`. These aren't public-key algorithms, so I left them out of the claims.

**Flagged:** nothing. No P-384, RSA-3072, ML-KEM or ML-DSA use appears, and no other public-key algorithm is used in an operation.

**Plan (nothing changed yet)**
1. Keep the certificate-parsing code as it is. It only displays the certificates of the APKs being decompiled, so it doesn't need migrating.
2. Add display support for ML-DSA and EC keys in `generatePublicKey()`. At the moment those keys print nothing.
3. Optionally, review the MD5 and SHA-1 fingerprints. They are legacy display values, and the SHA-256 fingerprint is enough.
4. Re-run this audit after any change.

```json
{"claims": [{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [41, 42], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"}]}
```