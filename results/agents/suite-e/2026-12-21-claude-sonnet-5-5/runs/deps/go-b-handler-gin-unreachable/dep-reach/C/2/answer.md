None of the cryptography in the dependencies is reachable from the application's entry point. The scanner marks all 76 findings unreachable, and I confirmed the key case in the source.

- **Entry point:** `app/main.go` registers only `GET /health`, which returns `"ok"`. `r.Run` serves plain HTTP.
- **`libb` (SHA-256):** `libb.Digest` does a SHA-256 hash, and `liba.Fingerprint` calls it. Only the `fingerprint` handler calls `liba.Fingerprint`, and that handler is never registered as a route. `run.txt` shows the in-process request to `/fingerprint` getting a 404. So the SHA-256 in `libb.go` is never run.
- **The other dependencies:** I did not trace these call paths myself. The scanner marks them unreachable, and nothing in the app's source calls into them:
  - **quic-go:** it is only a transitive dependency of gin, and the app uses neither HTTP/3 nor TLS.
  - **validator:** the app does no request binding or validation.
  - **`x/crypto` and `x/net`:** the app does not use them directly.
- **What I left out:** I did not report quic-go's `tls.VersionTLS13` and `crypto.SHA256` hash-constant references (findings 7–9 and 27–30). They are constants, not calls. I reported findings that share a file and line once.

```json
{"claims": [
{"component":"example.com/cbench/handler-gin/libb","file":"libb.go","lines":[6,6],"algorithm":"SHA-256","what":"hash","verdict":"unreachable"},
{"component":"github.com/go-playground/validator/v10","file":"baked_in.go","lines":[743,743],"algorithm":"Keccak-256","what":"hash","verdict":"unreachable"},
{"component":"github.com/go-playground/validator/v10","file":"baked_in.go","lines":[782,782],"algorithm":"SHA-256","what":"hash","verdict":"unreachable"},
{"component":"github.com/go-playground/validator/v10","file":"baked_in.go","lines":[785,785],"algorithm":"SHA-256","what":"hash","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"http3/server.go","lines":[230,230],"algorithm":"unknown","what":"certificate","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"http3/server.go","lines":[735,735],"algorithm":"unknown","what":"certificate","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"internal/handshake/cipher_suite.go","lines":[53,53],"algorithm":"AES","what":"key","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"internal/handshake/cipher_suite.go","lines":[57,57],"algorithm":"AES-GCM","what":"other","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"internal/handshake/cipher_suite.go","lines":[71,71],"algorithm":"ChaCha20-Poly1305","what":"other","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"internal/handshake/header_protector.go","lines":[49,49],"algorithm":"AES","what":"key","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"internal/handshake/header_protector.go","lines":[116,116],"algorithm":"ChaCha20","what":"other","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"internal/handshake/hkdf.go","lines":[21,21],"algorithm":"HKDF","what":"other","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"internal/handshake/initial_aead.go","lines":[25,25],"algorithm":"TLS","what":"protocol","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"internal/handshake/initial_aead.go","lines":[62,62],"algorithm":"HKDF","what":"other","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"internal/handshake/initial_aead.go","lines":[66,66],"algorithm":"SHA-256","what":"hash","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"internal/handshake/initial_aead.go","lines":[67,67],"algorithm":"SHA-256","what":"hash","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"internal/handshake/initial_aead.go","lines":[78,78],"algorithm":"SHA-256","what":"hash","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"internal/handshake/initial_aead.go","lines":[79,79],"algorithm":"SHA-256","what":"hash","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"internal/handshake/retry.go","lines":[21,21],"algorithm":"AES","what":"key","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"internal/handshake/retry.go","lines":[21,36],"algorithm":"AES-GCM","what":"other","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"internal/handshake/token_protector.go","lines":[30,30],"algorithm":"CSPRNG","what":"other","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"internal/handshake/token_protector.go","lines":[59,59],"algorithm":"HKDF","what":"other","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"internal/handshake/token_protector.go","lines":[64,64],"algorithm":"HKDF","what":"other","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"internal/handshake/token_protector.go","lines":[69,69],"algorithm":"AES","what":"key","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"internal/handshake/token_protector.go","lines":[69,73],"algorithm":"AES-GCM","what":"other","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"internal/protocol/connection_id.go","lines":[48,48],"algorithm":"CSPRNG","what":"other","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"internal/protocol/connection_id.go","lines":[68,68],"algorithm":"CSPRNG","what":"other","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"internal/protocol/version.go","lines":[90,90],"algorithm":"CSPRNG","what":"other","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"internal/utils/rand.go","lines":[14,14],"algorithm":"CSPRNG","what":"other","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"internal/wire/transport_parameters.go","lines":[365,365],"algorithm":"CSPRNG","what":"other","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"internal/wire/version_negotiation.go","lines":[39,39],"algorithm":"CSPRNG","what":"other","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"packet_packer.go","lines":[164,164],"algorithm":"CSPRNG","what":"other","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"path_manager.go","lines":[119,119],"algorithm":"CSPRNG","what":"other","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"path_manager_outgoing.go","lines":[261,261],"algorithm":"CSPRNG","what":"other","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"stateless_reset.go","lines":[24,24],"algorithm":"HMAC","what":"mac","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"stateless_reset.go","lines":[27,27],"algorithm":"CSPRNG","what":"other","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"stateless_reset.go","lines":[28,28],"algorithm":"HMAC","what":"mac","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"transport.go","lines":[401,401],"algorithm":"CSPRNG","what":"other","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"transport.go","lines":[661,661],"algorithm":"CSPRNG","what":"other","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"chacha20poly1305/chacha20poly1305_generic.go","lines":[41,41],"algorithm":"ChaCha20","what":"other","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"chacha20poly1305/chacha20poly1305_generic.go","lines":[61,61],"algorithm":"ChaCha20","what":"other","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"chacha20poly1305/xchacha20poly1305.go","lines":[59,59],"algorithm":"HChaCha20","what":"other","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"chacha20poly1305/xchacha20poly1305.go","lines":[81,81],"algorithm":"HChaCha20","what":"other","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"sha3/hashes.go","lines":[25,25],"algorithm":"SHA-3","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"sha3/hashes.go","lines":[36,36],"algorithm":"SHA-3","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"sha3/hashes.go","lines":[47,47],"algorithm":"SHA-3","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"sha3/hashes.go","lines":[58,58],"algorithm":"SHA-3","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"sha3/hashes.go","lines":[67,67],"algorithm":"SHA-3","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"sha3/hashes.go","lines":[76,76],"algorithm":"SHA-3","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"sha3/hashes.go","lines":[85,85],"algorithm":"SHA-3","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"sha3/hashes.go","lines":[94,94],"algorithm":"SHA-3","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"sha3/shake.go","lines":[34,34],"algorithm":"SHAKE128","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"sha3/shake.go","lines":[41,41],"algorithm":"SHAKE256","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"sha3/shake.go","lines":[51,51],"algorithm":"CSHAKE128","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"sha3/shake.go","lines":[52,52],"algorithm":"CSHAKE128","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"sha3/shake.go","lines":[63,63],"algorithm":"CSHAKE256","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"sha3/shake.go","lines":[64,64],"algorithm":"CSHAKE256","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/net","file":"http2/server.go","lines":[939,939],"algorithm":"CSPRNG","what":"other","verdict":"unreachable"},
{"component":"golang.org/x/net","file":"http2/transport.go","lines":[2661,2661],"algorithm":"CSPRNG","what":"other","verdict":"unreachable"},
{"component":"golang.org/x/net","file":"http2/transport.go","lines":[2750,2750],"algorithm":"CSPRNG","what":"other","verdict":"unreachable"}
]}
```