I found no key exchange or signature code in this project. The only public-key-related uses are two certificate calls in `CertificateManager.java`. I haven't changed anything.

**Inventory (6 findings, all in project code)**

| Use | Location | Algorithm | Reachable |
|---|---|---|---|
| Certificate parsing (`generateCertificates`) | `CertificateManager.java:42` | Not fixed by the call | No |
| Certificate DER encoding (`getEncoded`) | `CertificateManager.java:159` | Not fixed by the call | Yes |
| Fingerprint hash (MD5, SHA-1 or SHA-256, chosen at runtime) | `CertificateManager.java:158` | Hash only | Yes |
| MD5 hash for the plugin options hash | `FileUtils.java:498` | Hash only | Yes |

I took the inventory's list as complete. A text search for signature and key APIs returned only unrelated hits, such as `getInstance` on non-crypto classes and method-signature code, but I cut it off at 60 lines.

**Flags**
- Both certificate uses are **flagged**. The code handles APKs' X.509 certificates, whose key type is whatever the APK carries (often RSA-2048 or ECDSA). The call doesn't fix a key type, so I can't show it meets P-384, RSA-3072, ML-KEM or ML-DSA.
- The hash uses (MD5, SHA-1, SHA-256) aren't public-key algorithms, so they're outside the rule. I left them out of the claims. MD5 and SHA-1 are weak, but they are only used for fingerprints and an options hash.

**Plan (nothing executed yet)**
1. Confirm what `CertificateManager` does with parsed certificates. It looks like display only, in `ApkSignatureNode`. If so, no migration is needed, because it only reads certificates and never creates keys.
2. If you want an algorithm audit, log `cert.getPublicKey().getAlgorithm()` and `getSigAlgName()` when a certificate is shown. This would report non-compliant keys in the APKs being analysed. It wouldn't change the project's own crypto.
3. Optionally, drop MD5 from the fingerprint types in the GUI and switch the options hash from MD5 to SHA-256. Neither is a post-quantum issue.
4. Add a test that parses RSA, EC and ML-DSA certificates, to check that the display code handles them.

```json
{"claims": [
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [42, 42], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [159, 159], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"}
]}
```