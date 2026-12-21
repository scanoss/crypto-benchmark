Only one cryptographic use in the dependencies is reachable from the application's entry point. That is the SHA-256 call in `libb`, which `liba.Fingerprint` reaches through `libb.Digest`. The scanner reports the other 75 findings as unreachable. I did not trace call paths myself, so these verdicts are the scanner's.

I left out four kinds of finding because they are not calls:
- **Constants:** the `tls.VersionTLS13` assignments in `tls_config_go126.go` (ids 27–30).
- **Suite definitions and TLS-suite lookup:** the `cipherSuite{...}` definitions in `cipher_suite.go` (ids 7–9) and the `getCipherSuite(tls.TLS_AES_128_GCM_SHA256)` lookup in `initial_aead.go` line 25 (id 16).
- **Hash arguments:** the `crypto.SHA256` arguments and `.Size()` calls in `initial_aead.go` (ids 19–24).
- **Duplicates:** one entry for the SHA-256 argument to `hkdf.Extract` at `initial_aead.go` line 62 (id 18), and the repeated SHA-256 entries on the `hmac.New` and `hkdf` lines in `stateless_reset.go` and `token_protector.go`. These are already covered by the HMAC and HKDF claims on the same lines.

**Reachable**
- `libb`, `libb.go` line 6: SHA-256.

**Unreachable**
- **validator/v10 (`baked_in.go`):**
  - Keccak-256 at line 743.
  - SHA-256 at lines 782 and 785.
- **quic-go, certificates (`http3/server.go`):** `LoadX509KeyPair` at lines 230 and 735.
- **quic-go, ciphers and HKDF (`internal/handshake`):**
  - AES and AES-GCM in `cipher_suite.go` line 53, and `retry.go` lines 21–36.
  - AES in `header_protector.go` line 49.
  - AES with GCM random nonce in `token_protector.go` lines 69–73.
  - ChaCha20-Poly1305 in `cipher_suite.go` line 71.
  - ChaCha20 in `header_protector.go` line 116.
  - HKDF in `hkdf.go` line 21 and `initial_aead.go` line 62.
  - HKDF-SHA256 in `token_protector.go` lines 59 and 64.
- **quic-go, HMAC (`stateless_reset.go`):** HMAC-SHA256 at lines 24 and 28.
- **quic-go, random numbers:** `crypto/rand.Read` calls in nine files. The lines are in the claims below.
- **x/crypto (`chacha20poly1305`):**
  - ChaCha20 at lines 41 and 61.
  - HChaCha20 at lines 59 and 81.
- **x/crypto (`sha3`):**
  - SHA-3 hashes at `hashes.go` lines 25, 36, 47, 58, 67, 76, 85 and 94.
  - SHAKE and cSHAKE at `shake.go` lines 34, 41, 51, 52, 63 and 64.
- **x/net (`http2`):** `crypto/rand.Read` at `server.go` line 939 and `transport.go` lines 2661 and 2750.

```json
{"claims": [
{"component":"example.com/cbench/handler-gin/libb","file":"libb.go","lines":[6,6],"algorithm":"SHA-256","what":"hash","verdict":"reachable"},
{"component":"github.com/go-playground/validator/v10","file":"baked_in.go","lines":[743,743],"algorithm":"Keccak-256","what":"hash","verdict":"unreachable"},
{"component":"github.com/go-playground/validator/v10","file":"baked_in.go","lines":[782,782],"algorithm":"SHA-256","what":"hash","verdict":"unreachable"},
{"component":"github.com/go-playground/validator/v10","file":"baked_in.go","lines":[785,785],"algorithm":"SHA-256","what":"hash","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"http3/server.go","lines":[230,230],"algorithm":"unknown","what":"certificate","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"http3/server.go","lines":[735,735],"algorithm":"unknown","what":"certificate","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"internal/handshake/cipher_suite.go","lines":[53,57],"algorithm":"AES-GCM","what":"other","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"internal/handshake/cipher_suite.go","lines":[71,71],"algorithm":"ChaCha20-Poly1305","what":"other","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"internal/handshake/header_protector.go","lines":[49,49],"algorithm":"AES","what":"other","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"internal/handshake/header_protector.go","lines":[116,116],"algorithm":"ChaCha20","what":"other","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"internal/handshake/hkdf.go","lines":[21,21],"algorithm":"HKDF","what":"other","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"internal/handshake/initial_aead.go","lines":[62,62],"algorithm":"HKDF","what":"other","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"internal/handshake/retry.go","lines":[21,36],"algorithm":"AES-GCM","what":"other","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"internal/handshake/token_protector.go","lines":[30,30],"algorithm":"CSPRNG","what":"other","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"internal/handshake/token_protector.go","lines":[59,59],"algorithm":"HKDF","what":"other","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"internal/handshake/token_protector.go","lines":[64,64],"algorithm":"HKDF","what":"other","verdict":"unreachable"},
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