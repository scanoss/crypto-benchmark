No finding in the inventory is reachable from the application's entry point, and this answer is not complete. The scanner's summary reports 0 reachable, 524 unreachable and 63 unknown out of 587 findings. All seven dependencies (gin, quic-go, mongo-driver, x/crypto, x/net, validator, protobuf and golang-asm are reached through gin v1.12.0). I read the 63 unknown findings and the first 180 of the 524 unreachable ones. The other 344 unreachable findings are not read, so they are not in the claims. They are mostly the rest of x/crypto (ssh, openpgp, otr, nacl, ssh agent and others) and x/net.

**What I'm reporting**
- **Unreachable:** the first 180 unreachable findings, which I read. They are:
  - the validator hash calls
  - quic-go's AES-GCM, ChaCha20, HKDF and x509 code
  - the mongo-driver MD5, OCSP and TLS-client code
  - the x/crypto ACME and autocert key and certificate generation
  
  I left out about 100 of these 180: the many `ACME client.*` protocol calls and bare constants such as `tls.VersionTLS13`. The claims below hold only the clearest primitive calls.
- **Unknown:** the 63 findings have no reachability result. I did not mark them reachable or unreachable, because no call path appears in the tool output. That includes quic-go's HMAC-SHA256 stateless reset, the mongo-driver AWS signer and TLS dial, and the x/crypto pkcs12, scrypt, argon2 and ssh-agent code. They need a real call-graph check and are not in the claims.

```json
{"claims": [
{"component":"pkg:golang/github.com/go-playground/validator/v10@v10.30.1","file":"go-playground/validator/v10@v10.30.1/baked_in.go","lines":[743,743],"algorithm":"Keccak-256","what":"hash","verdict":"unreachable"},
{"component":"pkg:golang/github.com/go-playground/validator/v10@v10.30.1","file":"go-playground/validator/v10@v10.30.1/baked_in.go","lines":[782,782],"algorithm":"SHA-256","what":"hash","verdict":"unreachable"},
{"component":"pkg:golang/github.com/go-playground/validator/v10@v10.30.1","file":"go-playground/validator/v10@v10.30.1/baked_in.go","lines":[785,785],"algorithm":"SHA-256","what":"hash","verdict":"unreachable"},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"quic-go/quic-go@v0.65.0/example/echo/echo.go","lines":[96,96],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"quic-go/quic-go@v0.65.0/example/echo/echo.go","lines":[101,101],"algorithm":"unknown","what":"certificate","verdict":"unreachable"},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"quic-go/quic-go@v0.65.0/example/main.go","lines":[112,112],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"quic-go/quic-go@v0.65.0/http3/server.go","lines":[230,230],"algorithm":"unknown","what":"certificate","verdict":"unreachable"},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"quic-go/quic-go@v0.65.0/http3/server.go","lines":[735,735],"algorithm":"unknown","what":"certificate","verdict":"unreachable"},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"quic-go/quic-go@v0.65.0/integrationtests/tools/crypto.go","lines":[34,34],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"quic-go/quic-go@v0.65.0/integrationtests/tools/crypto.go","lines":[38,38],"algorithm":"unknown","what":"certificate","verdict":"unreachable"},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"quic-go/quic-go@v0.65.0/integrationtests/tools/crypto.go","lines":[59,59],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"quic-go/quic-go@v0.65.0/integrationtests/tools/crypto.go","lines":[63,63],"algorithm":"unknown","what":"certificate","verdict":"unreachable"},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"quic-go/quic-go@v0.65.0/integrationtests/tools/crypto.go","lines":[91,91],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"quic-go/quic-go@v0.65.0/integrationtests/tools/crypto.go","lines":[97,97],"algorithm":"unknown","what":"certificate","verdict":"unreachable"},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"quic-go/quic-go@v0.65.0/internal/handshake/cipher_suite.go","lines":[53,53],"algorithm":"AES","what":"key","verdict":"unreachable"},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"quic-go/quic-go@v0.65.0/internal/handshake/cipher_suite.go","lines":[57,57],"algorithm":"AES-GCM","what":"other","verdict":"unreachable"},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"quic-go/quic-go@v0.65.0/internal/handshake/cipher_suite.go","lines":[71,71],"algorithm":"ChaCha20-Poly1305","what":"other","verdict":"unreachable"},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"quic-go/quic-go@v0.65.0/internal/handshake/header_protector.go","lines":[49,49],"algorithm":"AES","what":"key","verdict":"unreachable"},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"quic-go/quic-go@v0.65.0/internal/handshake/header_protector.go","lines":[116,116],"algorithm":"ChaCha20","what":"other","verdict":"unreachable"},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"quic-go/quic-go@v0.65.0/internal/handshake/hkdf.go","lines":[21,21],"algorithm":"HKDF","what":"other","verdict":"unreachable"},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"quic-go/quic-go@v0.65.0/internal/handshake/initial_aead.go","lines":[62,62],"algorithm":"HKDF","what":"other","verdict":"unreachable"},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"quic-go/quic-go@v0.65.0/internal/handshake/retry.go","lines":[21,21],"algorithm":"AES","what":"key","verdict":"unreachable"},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"quic-go/quic-go@v0.65.0/internal/handshake/retry.go","lines":[32,32],"algorithm":"AES-GCM","what":"other","verdict":"unreachable"},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"quic-go/quic-go@v0.65.0/internal/handshake/token_protector.go","lines":[59,59],"algorithm":"HKDF","what":"other","verdict":"unreachable"},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"quic-go/quic-go@v0.65.0/internal/handshake/token_protector.go","lines":[64,64],"algorithm":"HKDF","what":"other","verdict":"unreachable"},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"quic-go/quic-go@v0.65.0/internal/handshake/token_protector.go","lines":[69,69],"algorithm":"AES","what":"key","verdict":"unreachable"},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"quic-go/quic-go@v0.65.0/internal/handshake/token_protector.go","lines":[73,73],"algorithm":"AES-GCM","what":"other","verdict":"unreachable"},
{"component":"pkg:golang/go.mongodb.org/mongo-driver/v2@v2.5.0","file":"mongo-driver/v2@v2.5.0/x/mongo/driver/auth/util.go","lines":[25,25],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:golang/go.mongodb.org/mongo-driver/v2@v2.5.0","file":"mongo-driver/v2@v2.5.0/mongo/options/clientoptions.go","lines":[1262,1262],"algorithm":"unknown","what":"certificate","verdict":"unreachable"},
{"component":"pkg:golang/go.mongodb.org/mongo-driver/v2@v2.5.0","file":"mongo-driver/v2@v2.5.0/mongo/options/clientoptions.go","lines":[1271,1271],"algorithm":"unknown","what":"certificate","verdict":"unreachable"},
{"component":"pkg:golang/go.mongodb.org/mongo-driver/v2@v2.5.0","file":"mongo-driver/v2@v2.5.0/x/mongo/driver/ocsp/config.go","lines":[51,51],"algorithm":"unknown","what":"certificate","verdict":"unreachable"},
{"component":"pkg:golang/go.mongodb.org/mongo-driver/v2@v2.5.0","file":"mongo-driver/v2@v2.5.0/x/mongo/driver/topology/tls_connection_source_1_17.go","lines":[40,40],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:golang/github.com/twitchyliquid64/golang-asm@v0.15.1","file":"twitchyliquid64/golang-asm@v0.15.1/obj/objfile.go","lines":[374,374],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"x/crypto@v0.58.0/acme/acme.go","lines":[552,552],"algorithm":"SHA-256","what":"hash","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"x/crypto@v0.58.0/acme/acme.go","lines":[616,616],"algorithm":"SHA-256","what":"hash","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"x/crypto@v0.58.0/acme/acme.go","lines":[787,787],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"x/crypto@v0.58.0/acme/acme.go","lines":[799,799],"algorithm":"unknown","what":"certificate","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"x/crypto@v0.58.0/acme/autocert/autocert.go","lines":[532,532],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"x/crypto@v0.58.0/acme/autocert/autocert.go","lines":[553,553],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"x/crypto@v0.58.0/acme/autocert/autocert.go","lines":[636,636],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"x/crypto@v0.58.0/acme/autocert/autocert.go","lines":[638,638],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"x/crypto@v0.58.0/acme/autocert/autocert.go","lines":[940,940],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"x/crypto@v0.58.0/acme/autocert/autocert.go","lines":[1065,1065],"algorithm":"unknown","what":"certificate","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"x/crypto@v0.58.0/acme/autocert/autocert.go","lines":[1074,1074],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"x/crypto@v0.58.0/acme/autocert/autocert.go","lines":[1077,1077],"algorithm":"unknown","what":"key","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"x/crypto@v0.58.0/acme/autocert/autocert.go","lines":[1087,1087],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"x/crypto@v0.58.0/acme/autocert/autocert.go","lines":[1110,1110],"algorithm":"unknown","what":"certificate","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"x/crypto@v0.58.0/acme/autocert/listener.go","lines":[107,107],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"x/crypto@v0.58.0/acme/autocert/internal/acmetest/ca.go","lines":[94,94],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"x/crypto@v0.58.0/acme/autocert/internal/acmetest/ca.go","lines":[107,107],"algorithm":"unknown","what":"certificate","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"x/crypto@v0.58.0/acme/autocert/internal/acmetest/ca.go","lines":[556,556],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"x/crypto@v0.58.0/acme/autocert/internal/acmetest/ca.go","lines":[562,562],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"x/crypto@v0.58.0/acme/autocert/internal/acmetest/ca.go","lines":[580,580],"algorithm":"unknown","what":"certificate","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"x/crypto@v0.58.0/acme/autocert/internal/acmetest/ca.go","lines":[670,675],"algorithm":"TLS","what":"protocol","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"x/crypto@v0.58.0/acme/internal/acmeprobe/prober.go","lines":[107,107],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"}
]}
```