The inventory shows no use of quantum-vulnerable public-key algorithms (RSA, ECDSA, DH and so on) in this project's own code. It lists only six findings, in two files.

**Not quantum-breakable (hashes):**
- `jadx-core/.../FileUtils.java:498` uses MD5.
- `jadx-gui/.../CertificateManager.java:158` uses MD5, SHA-1 and SHA-256, depending on the `type` argument. This is one call that the scanner reported three times.
- Hashes are not broken by Shor's algorithm. MD5 and SHA-1 are weak for classical reasons, so replace them for that reason, not for post-quantum ones.

**Certificate handling (a use of public-key material, but no algorithm is fixed):**
- `CertificateManager.java:42` parses certificates with `CertificateFactory.generateCertificates`. The scanner marks it unreachable.
- `CertificateManager.java:159` calls `cert.getEncoded()` to get the certificate's DER bytes for the fingerprint. The key algorithm inside the certificate is not fixed by this call.
- These two calls only parse a certificate and re-encode it. I did not count them as quantum-breakable uses. The jadx GUI uses them to show APK signing certificates, and those certificates are usually RSA or ECDSA. That is data the tool reads, not a signing, verification or key-exchange operation the project performs.

**Verdict:** On this inventory, the repository has no public-key operations of its own to migrate. That covers signing, verifying, key exchange, encryption and key generation. The only thing to watch is that certificate parsing could meet classical RSA or EC keys at runtime. This rests on the scanner's six findings, and I did not check the source files myself.

```json
{"claims": []}
```