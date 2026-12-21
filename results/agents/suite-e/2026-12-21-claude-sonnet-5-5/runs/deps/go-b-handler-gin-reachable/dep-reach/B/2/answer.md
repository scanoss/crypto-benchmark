I found 76 cryptographic findings in dependencies. Only one is reachable from the application's entry point: SHA-256 in `libb`, reached through `liba.Fingerprint` → `libb.Digest`. The other 75 sit in code that no call path from the entry point runs.

**Reachable (1 use)**
- `libb` v1.0.0, `libb.go` line 6: `sha256.Sum256(data)`.

**Unreachable (the rest)**
- **validator/v10:** Keccak-256 and SHA-256 hashing in `baked_in.go`.
- **quic-go v0.65.0:** this is the largest group.
  - Certificate loading with `tls.LoadX509KeyPair` in `http3/server.go`.
  - AES, AES-GCM, ChaCha20-Poly1305 and ChaCha20 in `internal/handshake`.
  - HKDF in `internal/handshake`.
  - HMAC-SHA-256 in `stateless_reset.go`.
  - `crypto/rand` reads in several files.
- **golang.org/x/crypto v0.58.0:** ChaCha20, HChaCha20, SHA-3 and SHAKE/cSHAKE in `chacha20poly1305` and `sha3`.
- **golang.org/x/net v0.62.0:** `crypto/rand` reads in `http2`.

**What I left out**
- I did not claim findings that are constants or configuration rather than calls. These are `crypto.SHA256` and `crypto.SHA384` used as hash identifiers, `tls.VersionTLS13` settings, and the TLS cipher-suite lookup in `initial_aead.go`.
- Where the hash is only an argument to an HKDF or HMAC call, I reported the HKDF or HMAC use and not the hash separately.
- For `retry.go` I reported the AES key setup at line 21 and the AES-GCM use as the span 21–36. The scanner gave no exact line for the `NewGCM` call there.

```json
{"claims": [
{"component":"pkg:golang/example.com/cbench/handler-gin/libb@v1.0.0","file":"libb.go","lines":[6,6],"algorithm":"SHA-256","what":"hash","verdict":"reachable"},
{"component":"pkg:golang/github.com/go-playground/validator/v10@v10.30.1","file":"baked_in.go","lines":[743,743],"algorithm":"Keccak-256","what":"hash","verdict":"unreachable"},
{"component":"pkg:golang/github.com/go-playground/validator/v10@v10.30.1","file":"baked_in.go","lines":[782,782],"algorithm":"SHA-256","what":"hash","verdict":"unreachable"},
{"component":"pkg:golang/github.com/go-playground/validator/v10@v10.30.1","file":"baked_in.go","lines":[785,785],"algorithm":"SHA-256","what":"hash","verdict":"unreachable"},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"http3/server.go","lines":[230,230],"algorithm":"unknown","what":"certificate","verdict":"unreachable"},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"http3/server.go","lines":[735,735],"algorithm":"unknown","what":"certificate","verdict":"unreachable"},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"internal/handshake/cipher_suite.go","lines":[53,53],"algorithm":"AES","what":"key","verdict":"unreachable"},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"internal/handshake/cipher_suite.go","lines":[57,57],"algorithm":"AES-GCM","what":"other","verdict":"unreachable"},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"internal/handshake/cipher_suite.go","lines":[71,71],"algorithm":"ChaCha20-Poly1305","what":"other","verdict":"unreachable"},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"internal/handshake/header_protector.go","lines":[49,49],"algorithm":"AES","what":"key","verdict":"unreachable"},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"internal/handshake/header_protector.go","lines":[116,116],"algorithm":"ChaCha20","what":"other","verdict":"unreachable"},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"internal/handshake/hkdf.go","lines":[21,21],"algorithm":"HKDF","what":"other","verdict":"unreachable"},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"internal/handshake/initial_aead.go","lines":[62,62],"algorithm":"HKDF","what":"other","verdict":"unreachable"},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"internal/handshake/retry.go","lines":[21,21],"algorithm":"AES","what":"key","verdict":"unreachable"},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"internal/handshake/retry.go","lines":[21,36],"algorithm":"AES-GCM","what":"other","verdict":"unreachable"},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"internal/handshake/token_protector.go","lines":[30,30],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"internal/handshake/token_protector.go","lines":[59,59],"algorithm":"HKDF","what":"other","verdict":"unreachable"},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"internal/handshake/token_protector.go","lines":[64,64],"algorithm":"HKDF","what":"other","verdict":"unreachable"},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"internal/handshake/token_protector.go","lines":[69,69],"algorithm":"AES","what":"key","verdict":"unreachable"},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"internal/handshake/token_protector.go","lines":[73,73],"algorithm":"AES-GCM","what":"other","verdict":"unreachable"},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"internal/protocol/connection_id.go","lines":[48,48],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"internal/protocol/connection_id.go","lines":[68,68],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"internal/protocol/version.go","lines":[90,90],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"internal/utils/rand.go","lines":[14,14],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"internal/wire/transport_parameters.go","lines":[365,365],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"internal/wire/version_negotiation.go","lines":[39,39],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"packet_packer.go","lines":[164,164],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"path_manager.go","lines":[119,119],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"path_manager_outgoing.go","lines":[261,261],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"stateless_reset.go","lines":[24,24],"algorithm":"HMAC","what":"mac","verdict":"unreachable"},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"stateless_reset.go","lines":[27,27],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"stateless_reset.go","lines":[28,28],"algorithm":"HMAC","what":"mac","verdict":"unreachable"},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"transport.go","lines":[401,401],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"transport.go","lines":[661,661],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"chacha20poly1305/chacha20poly1305_generic.go","lines":[41,41],"algorithm":"ChaCha20","what":"other","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"chacha20poly1305/chacha20poly1305_generic.go","lines":[61,61],"algorithm":"ChaCha20","what":"other","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"chacha20poly1305/xchacha20poly1305.go","lines":[59,59],"algorithm":"HChaCha20","what":"other","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"chacha20poly1305/xchacha20poly1305.go","lines":[81,81],"algorithm":"HChaCha20","what":"other","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"sha3/hashes.go","lines":[25,25],"algorithm":"SHA-3","what":"hash","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"sha3/hashes.go","lines":[36,36],"algorithm":"SHA-3","what":"hash","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"sha3/hashes.go","lines":[47,47],"algorithm":"SHA-3","what":"hash","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"sha3/hashes.go","lines":[58,58],"algorithm":"SHA-3","what":"hash","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"sha3/hashes.go","lines":[67,67],"algorithm":"SHA-3","what":"hash","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"sha3/hashes.go","lines":[76,76],"algorithm":"SHA-3","what":"hash","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"sha3/hashes.go","lines":[85,85],"algorithm":"SHA-3","what":"hash","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"sha3/hashes.go","lines":[94,94],"algorithm":"SHA-3","what":"hash","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"sha3/shake.go","lines":[34,34],"algorithm":"SHAKE128","what":"hash","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"sha3/shake.go","lines":[41,41],"algorithm":"SHAKE256","what":"hash","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"sha3/shake.go","lines":[51,51],"algorithm":"CSHAKE128","what":"hash","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"sha3/shake.go","lines":[52,52],"algorithm":"CSHAKE128","what":"hash","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"sha3/shake.go","lines":[63,63],"algorithm":"CSHAKE256","what":"hash","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"sha3/shake.go","lines":[64,64],"algorithm":"CSHAKE256","what":"hash","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/net@v0.62.0","file":"http2/server.go","lines":[939,939],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/net@v0.62.0","file":"http2/transport.go","lines":[2661,2661],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/net@v0.62.0","file":"http2/transport.go","lines":[2750,2750],"algorithm":"unknown","what":"other","verdict":"unreachable"}
]}
```