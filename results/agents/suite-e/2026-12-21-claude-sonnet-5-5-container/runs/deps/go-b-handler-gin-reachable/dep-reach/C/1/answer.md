I used the scanner's inventory for this answer and did not open the source files. The scanner's call chains mark exactly one dependency use as reachable from the application's entry point.

**Reachable (1 use)**
- `libb` is a local module that the application reaches through `liba.Fingerprint`, which calls `libb.Digest`. `libb.go` line 6 runs `sha256.Sum256(data)`, a SHA-256 hash. The scanner marks this one as a framework entry.

**Unreachable (all other uses, none called from the entry point)**
- **quic-go v0.65.0:**
  - Ciphers: AES, AES-GCM and ChaCha20-Poly1305 in the handshake package, plus the ChaCha20 and AES header protection.
  - Key derivation and MACs: HKDF in the initial AEAD and token protector, and HMAC-SHA256 in `stateless_reset.go`.
  - Randomness: `crypto/rand` reads in about 14 places.
  - Certificates: `tls.LoadX509KeyPair` in `http3/server.go`.
- **validator v10.30.1:** Keccak-256 (`NewLegacyKeccak256`) and SHA-256 in `baked_in.go`.
- **golang.org/x/crypto v0.58.0:** the ChaCha20-Poly1305 and XChaCha20 code, and the SHA-3 and SHAKE wrappers.
- **golang.org/x/net v0.62.0:** `crypto/rand` reads in the HTTP/2 server and transport.

I left some scanner findings out of the claims because they are not calls:
- The `crypto.SHA256` and `crypto.SHA384` constants in quic-go's `cipher_suite.go`, and the same constant used as an argument or in `Size()` calls in `initial_aead.go`.
- The `tls.TLS_AES_128_GCM_SHA256` suite lookup and the `tls.VersionTLS13` settings.
- Findings that repeat a use already claimed on the same line, such as the hash entries beside the HKDF and HMAC calls.

Two claims are imprecise. The AES-GCM use in `retry.go` is reported over lines 21–36 because the scanner gave that range for it. The `shake.go` lines are reported once per call.

```json
{"claims": [
{"component":"example.com/cbench/handler-gin/libb","file":"libb.go","lines":[6,6],"algorithm":"SHA-256","what":"hash","verdict":"reachable"},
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
{"component":"github.com/quic-go/quic-go","file":"internal/handshake/initial_aead.go","lines":[62,62],"algorithm":"HKDF","what":"other","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"internal/handshake/retry.go","lines":[21,21],"algorithm":"AES","what":"key","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"internal/handshake/retry.go","lines":[21,36],"algorithm":"AES-GCM","what":"other","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"internal/handshake/token_protector.go","lines":[30,30],"algorithm":"CSPRNG","what":"other","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"internal/handshake/token_protector.go","lines":[59,59],"algorithm":"HKDF","what":"other","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"internal/handshake/token_protector.go","lines":[64,64],"algorithm":"HKDF","what":"other","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"internal/handshake/token_protector.go","lines":[69,69],"algorithm":"AES","what":"key","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"internal/handshake/token_protector.go","lines":[73,73],"algorithm":"AES-GCM","what":"other","verdict":"unreachable"},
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