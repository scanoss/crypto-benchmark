I could only partly enumerate this. The inventory holds 4,377 findings, and most are in Bouncy Castle and Nimbus. I read all the reachable findings and the first page of results for each other query, not every page. The list below is a sample, not a full census.

**How I labelled them.** The scanner gives each finding one of three reachability values: reachable, unreachable or unknown. I labelled "unknown" findings "unreachable", because the scanner found no call path from `run.halo.app.Application.main` to them. That is a judgement call. A path the scanner missed would make them reachable.

**Reachable from the entry point**
- **Nimbus JOSE+JWT, `RSAKeyGenerator`:** this is RSA key-pair generation. The scanner shows the path through `RSAKey.Builder.keyIDFromThumbprint`.
  - The generator constructor is at lines 58 and 72.
  - The `KeyPairGenerator.getInstance("RSA")` calls are at lines 89, 91 and 93.
  - `generateKeyPair()` is at line 105.
- **spring-security-core, `RsaKeyConverters`:** this parses an RSA private key (PKCS#8) at line 105.

**Not reached (no call path found)**
- **Nimbus, signing and verifying:** RSA (`RSASSASigner`, `RSASSAVerifier`), ECDSA (`ECDSASigner`, `ECDSAVerifier`) and Ed25519 (`Ed25519Signer`, `Ed25519Verifier`).
- **Nimbus, encryption and key agreement:** RSA-OAEP encrypt and decrypt (`RSAEncrypter`, `RSADecrypter`), ECDH encrypt and decrypt (`ECDHEncrypter`, `ECDHDecrypter`), and EC key generation.
- **Nimbus, SHA-1:** `X509CertUtils` line 280.
- **MD5 in other libraries:** postgresql (`MD5Digest`, `PasswordUtil`), angus-mail (`pop3/Protocol`, `smtp/DigestMD5`), netty `WebSocketUtil`, Spring Security `DigestAuthUtils`, and Bouncy Castle `MD5Digest`.
- **SHA-1 in other libraries:** netty `WebSocketUtil` and `FingerprintTrustManagerFactory`, r2dbc-mysql `AuthUtils`, and Bouncy Castle `SHA1Digest` and `SHA1.java`.
- **Bouncy Castle RSA:** PKCS1 and OAEP encodings, PSS and ISO9796 signers, `RSAKeyPairGenerator`, and `JcaContentSignerBuilder`.

I didn't page through DSA, X25519 or the remaining Bouncy Castle EC, Ed25519 and ECDH findings, so they are missing from the list.

```json
{"claims": [
{"component":"pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/jwk/gen/RSAKeyGenerator.java","lines":[58,58],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/jwk/gen/RSAKeyGenerator.java","lines":[72,72],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/jwk/gen/RSAKeyGenerator.java","lines":[89,89],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/jwk/gen/RSAKeyGenerator.java","lines":[91,91],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/jwk/gen/RSAKeyGenerator.java","lines":[93,93],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/jwk/gen/RSAKeyGenerator.java","lines":[105,105],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"pkg:maven/org.springframework.security/spring-security-core@7.2.0","file":"org/springframework/security/converter/RsaKeyConverters.java","lines":[105,105],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/crypto/RSASSASigner.java","lines":[115,115],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/crypto/RSASSAVerifier.java","lines":[88,88],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/crypto/RSAEncrypter.java","lines":[100,100],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/crypto/RSADecrypter.java","lines":[118,118],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/crypto/ECDSASigner.java","lines":[103,103],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/crypto/ECDSAVerifier.java","lines":[88,88],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/crypto/Ed25519Signer.java","lines":[75,75],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/crypto/Ed25519Verifier.java","lines":[75,75],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/crypto/ECDHEncrypter.java","lines":[127,127],"algorithm":"ECDH","what":"key-exchange","verdict":"unreachable"},
{"component":"pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/crypto/ECDHDecrypter.java","lines":[125,125],"algorithm":"ECDH","what":"key-exchange","verdict":"unreachable"},
{"component":"pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/crypto/ECDHEncrypter.java","lines":[255,261],"algorithm":"ECDH","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/crypto/ECDH1PUEncrypter.java","lines":[265,271],"algorithm":"ECDH","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/util/X509CertUtils.java","lines":[280,280],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.postgresql/postgresql@42.7.14","file":"org/postgresql/util/MD5Digest.java","lines":[33,33],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.postgresql/postgresql@42.7.14","file":"org/postgresql/util/PasswordUtil.java","lines":[121,121],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.eclipse.angus/angus-mail@2.0.5","file":"org/eclipse/angus/mail/pop3/Protocol.java","lines":[427,427],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.eclipse.angus/angus-mail@2.0.5","file":"org/eclipse/angus/mail/smtp/DigestMD5.java","lines":[78,78],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/io.netty/netty-codec-http@4.2.20.Final","file":"io/netty/handler/codec/http/websocketx/WebSocketUtil.java","lines":[37,37],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/io.netty/netty-codec-http@4.2.20.Final","file":"io/netty/handler/codec/http/websocketx/WebSocketUtil.java","lines":[52,52],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework.security/spring-security-web@7.2.0","file":"org/springframework/security/web/authentication/www/DigestAuthUtils.java","lines":[183,183],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/io.netty/netty-handler@4.2.20.Final","file":"io/netty/handler/ssl/util/FingerprintTrustManagerFactory.java","lines":[201,201],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/io.asyncer/r2dbc-mysql@1.4.3","file":"io/asyncer/r2dbc/mysql/authentication/AuthUtils.java","lines":[70,70],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/crypto/generators/RSAKeyPairGenerator.java","lines":[36,36],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/crypto/signers/PSSSigner.java","lines":[118,118],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/crypto/encodings/PKCS1Encoding.java","lines":[65,65],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/crypto/encodings/OAEPEncoding.java","lines":[43,43],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/digest/MD5.java","lines":[46,46],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/digest/SHA1.java","lines":[29,29],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcpkix-jdk18on@1.86","file":"org/bouncycastle/operator/jcajce/JcaContentSignerBuilder.java","lines":[76,76],"algorithm":"RSA","what":"signature","verdict":"unreachable"}
]}
```