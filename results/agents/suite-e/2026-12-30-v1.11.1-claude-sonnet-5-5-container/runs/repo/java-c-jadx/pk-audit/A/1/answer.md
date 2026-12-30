**Inventory.** The project is jadx. I found one public-key use in its Java source, and it's a certificate parse.

- `jadx-gui/.../CertificateManager.java:41-42` calls `CertificateFactory.getInstance("X.509")` and `generateCertificates`. This parses X.509 certificates from an APK signature block. The call doesn't fix a key algorithm, so I recorded it as "unknown" and marked it "allowed".
- The same class reads `RSAPublicKey` and `DSAPublicKey` fields for display (lines 92-123). It generates no keys and does no signing, verifying or key exchange, so I didn't count these as uses. It's worth knowing that the viewer handles RSA and DSA keys. DSA would be flagged if it were a real use.
- I found no key exchange, signing, verification or TLS/SSH code.
- The hash calls aren't public-key algorithms, so I left them out of the claims:
  - Certificate fingerprints use MD5, SHA-1 and SHA-256 (`CertificateManager.java:158`).
  - `FileUtils.java:498` uses MD5.
- My regex search could have missed uses written in other ways, such as through reflection or helper wrappers.

**Plan (nothing changed).**
1. Leave certificate parsing as it is, because it doesn't depend on a specific algorithm.
2. Keep the RSA and DSA display code. If the project wants it, add handling for EC keys and for ML-DSA keys once the JDK supports them.
3. Separately, consider dropping MD5 and SHA-1 from the fingerprint display, or labelling them as legacy. This is a hash matter and not part of the public-key migration.

```json
{"claims": [{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [41, 42], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"}]}
```