The repository has no quantum-vulnerable public-key use that it implements itself. It does rely on RSA for Alipay payments, through the Alipay SDK, so it is not fully ready.

- **Inventory scan:** the scanner found only two bcrypt password-hashing uses. That is a symmetric/hash primitive that a quantum computer does not break.
- **JWT:** `mall-security/.../JwtTokenUtil.java` signs and verifies tokens with a symmetric key (HS512, per the file's own comment). It is not public-key cryptography.
- **Alipay:** the project calls two Alipay SDK entry points that use RSA2, which is RSA with SHA-256. A quantum computer breaks RSA.
  - `AlipayClientConfig.java` line 19 creates `DefaultAlipayClient` with the app private key, the Alipay public key and sign type `RSA2` (set in `AlipayConfig.java` line 56). The SDK uses these to sign requests and verify responses.
  - `AlipayServiceImpl.java` line 86 calls `AlipaySignature.rsaCheckV1(...)` to verify the RSA signature on Alipay's callback.

I did not read the Alipay SDK's own code, so the RSA operations are inferred from the `RSA2` sign type and the `rsaCheckV1` call. Moving off RSA depends on Alipay supporting a post-quantum scheme.

```json
{"claims": [
{"component": "", "file": "mall-portal/src/main/java/com/macro/mall/portal/config/AlipayClientConfig.java", "lines": [19, 19], "algorithm": "RSA", "what": "signature", "verdict": ""},
{"component": "", "file": "mall-portal/src/main/java/com/macro/mall/portal/service/impl/AlipayServiceImpl.java", "lines": [86, 86], "algorithm": "RSA", "what": "signature", "verdict": ""}
]}
```