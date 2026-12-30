I found no cryptography in the dependencies that the application reaches from its entry point. All 76 findings are unreachable. I checked the one that could plausibly be live against the source. The others rest on the scanner's call-path result, which I did not trace by hand.

- **`libb` SHA-256 (`libb.go:6`)**: the handler `fingerprint` calls `liba.Fingerprint`, which calls `libb.Digest`, which hashes with SHA-256. But `main.go` never registers `fingerprint` on the router. The only route is `/health`. A request to `/fingerprint` returns 404, which `run.txt` confirms. So the hash is never executed.
- **`quic-go`**: gin pulls it in, but the app starts with `r.Run`, which uses plain `net/http`. Its HTTP/3, handshake, AES, ChaCha20, HKDF, HMAC and random-number uses are never invoked.
- **`validator` (`baked_in.go`)**: the validator package is present as a gin dependency. The only route is `/health`, which binds nothing, so these hashes (Keccak-256, SHA-256) are not reached.
- **`x/crypto`**: the ChaCha20, SHA-3 and SHAKE code is only reachable through the other dependencies above, so it is not reached either.
- **`x/net` http2**: the random-number reads are not reached, because the server runs plain HTTP.

The claims below list every finding by file and line. Two of them differ slightly from the scanner's call lines. The AES-GCM pair in `cipher_suite.go` is the AES-GCM setup at lines 53–57. The one in `retry.go` is lines 21–36. The two `tls.LoadX509KeyPair` findings in `http3/server.go` are certificate loading.

```json
{"claims": [
{"component":"example.com/cbench/handler-gin/libb","file":"libb.go","lines":[6,6],"algorithm":"SHA-256","what":"hash","verdict":"unreachable"},
{"component":"github.com/go-playground/validator/v10","file":"baked_in.go","lines":[743,743],"algorithm":"Keccak-256","what":"hash","verdict":"unreachable"},
{"component":"github.com/go-playground/validator/v10","file":"baked_in.go","lines":[782,782],"algorithm":"SHA-256","what":"hash","verdict":"unreachable"},
{"component":"github.com/go-playground/validator/v10","file":"baked_in.go","lines":[785,785],"algorithm":"SHA-256","what":"hash","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"http3/server.go","lines":[230,230],"algorithm":"unknown","what":"certificate","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"http3/server.go","lines":[735,735],"algorithm":"unknown","what":"certificate","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"internal/handshake/cipher_suite.go","lines":[53,53],"algorithm":"AES","what":"key","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"internal/handshake/cipher_suite.go","lines":[53,57],"algorithm":"AES-GCM","what":"other","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"internal/handshake/cipher_suite.go","lines":[71,71],"algorithm":"ChaCha20-Poly1305","what":"other","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"internal/handshake/header_protector.go","lines":[49,49],"algorithm":"AES","what":"key","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"internal/handshake/header_protector.go","lines":[116,116],"algorithm":"ChaCha20","what":"other","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"internal/handshake/hkdf.go","lines":[21,21],"algorithm":"HKDF","what":"other","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"internal/handshake/initial_aead.go","lines":[25,25],"algorithm":"TLS","what":"protocol","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"internal/handshake/initial_aead.go","lines":[62,62],"algorithm":"HKDF","what":"other","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"internal/handshake/initial_aead.go","lines":[66,67],"algorithm":"SHA-256","what":"hash","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"internal/handshake/initial_aead.go","lines":[78,79],"algorithm":"SHA-256","what":"hash","verdict":"unreachable"},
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
{"component":"golang.org/x/crypto","file":"sha3/shake.go","lines":[51,52],"algorithm":"CSHAKE128","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"sha3/shake.go","lines":[63,64],"algorithm":"CSHAKE256","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/net","file":"http2/server.go","lines":[939,939],"algorithm":"CSPRNG","what":"other","verdict":"unreachable"},
{"component":"golang.org/x/net","file":"http2/transport.go","lines":[2661,2661],"algorithm":"CSPRNG","what":"other","verdict":"unreachable"},
{"component":"golang.org/x/net","file":"http2/transport.go","lines":[2750,2750],"algorithm":"CSPRNG","what":"other","verdict":"unreachable"}
]}
```