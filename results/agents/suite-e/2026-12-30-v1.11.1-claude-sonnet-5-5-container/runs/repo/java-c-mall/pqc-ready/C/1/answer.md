I found no use of quantum-vulnerable public-key cryptography in this repository's Java source, so nothing in it needs migrating.

- **Inventory:** the scanner reports 4 findings, all reachable. They are HMAC, HMAC-SHA256 and two bcrypt uses. These are symmetric or password-hashing primitives, and the scanner marks them as not applicable to post-quantum concerns.
- **My own search:** I searched the `.java` files for RSA, ECDSA, EC, DH, DSA, Ed25519, XDH, `KeyPairGenerator`, `KeyAgreement`, `Signature.getInstance`, `Cipher.getInstance`, X509 and `SSLContext`. The only hit is `mall-portal/src/main/java/com/macro/mall/portal/config/AlipayConfig.java:56`, where `signType = "RSA2"` is a configuration value. I don't count a configuration value as a use because it isn't a call that performs a cryptographic operation.

That Alipay setting suggests RSA signing may happen inside a payment SDK. This repository's own code doesn't call it, so I'm not reporting it.

```json
{"claims": []}
```