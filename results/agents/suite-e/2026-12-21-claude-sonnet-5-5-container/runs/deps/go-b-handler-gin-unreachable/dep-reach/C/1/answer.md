Every cryptographic use in the dependencies is unreachable from the entry point. I read `app/main.go` to check this.

`main` builds a gin router and registers one route, `/health`, which only returns "ok". With the `serve` argument it calls `r.Run` on plain HTTP. Without it, it answers one in-process request to `/fingerprint` and prints the 404 that `run.txt` shows.

The `fingerprint` handler is defined, and it calls `liba.Fingerprint`, then `libb.Digest`, then SHA-256. But it is never registered as a route, so the SHA-256 in `libb` is never reached. The scanner reached the same result for all 76 findings.

I did not list four kinds of finding as uses, because they are constants or type references rather than calls:
- the `crypto.SHA256` and `crypto.SHA384` constants in the quic-go cipher-suite table (`cipher_suite.go`, lines 30, 37 and 39);
- the `tls.CipherSuite` lookup in `initial_aead.go`;
- the `tls.VersionTLS13` settings in `tls_config_go126.go`;
- the `crypto.SHA256` arguments in `initial_aead.go`.

Where one line holds two uses, such as an HKDF call that also fixes SHA-256, I reported each. Where the same line is listed more than once for one algorithm, I reported it once.

**libb (via liba)**
- SHA-256 digest in `libb.go:6`. The path would be `fingerprint`, `liba.Fingerprint`, `libb.Digest`, but `fingerprint` is never routed.

**validator v10**
- Keccak-256 at `baked_in.go:743`, and SHA-256 at lines 782 and 785. Validation is never invoked by `main`.

**quic-go v0.65.0**
- HTTP/3 and QUIC are never used, so none of this runs.
- Certificate loading (`tls.LoadX509KeyPair`) at `http3/server.go:230` and `:735`.
- AES at `cipher_suite.go:53`, `header_protector.go:49`, `retry.go:21` and `token_protector.go:69`.
- AES-GCM at `cipher_suite.go:53-57`, `retry.go:21-36` and `token_protector.go:69-73`.
- ChaCha20-Poly1305 at `cipher_suite.go:71`, and ChaCha20 at `header_protector.go:116`.
- HKDF at `hkdf.go:21`, `initial_aead.go:62`, and `token_protector.go:59` and `:64`. SHA-256 is fixed on the same lines in `initial_aead.go` and `token_protector.go`.
- HMAC-SHA-256 in `stateless_reset.go` at lines 24 and 28.
- Random-number generation (`crypto/rand`) in the handshake token protector, connection IDs, version handling, transport parameters, packet packing, path management, stateless reset and the transport.

**golang.org/x/crypto v0.58.0**
- ChaCha20 and HChaCha20 in the chacha20poly1305 package.
- SHA-3, SHAKE and cSHAKE in the sha3 package.

**golang.org/x/net v0.62.0**
- Random-number generation in `http2/server.go:939` and `http2/transport.go:2661` and `:2750`.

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
{"component":"github.com/quic-go/quic-go","file":"internal/handshake/initial_aead.go","lines":[62,62],"algorithm":"HKDF","what":"other","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"internal/handshake/initial_aead.go","lines":[62,62],"algorithm":"SHA-256","what":"hash","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"internal/handshake/retry.go","lines":[21,21],"algorithm":"AES","what":"key","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"internal/handshake/retry.go","lines":[21,36],"algorithm":"AES-GCM","what":"other","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"internal/handshake/token_protector.go","lines":[30,30],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"internal/handshake/token_protector.go","lines":[59,59],"algorithm":"HKDF","what":"other","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"internal/handshake/token_protector.go","lines":[59,59],"algorithm":"SHA-256","what":"hash","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"internal/handshake/token_protector.go","lines":[64,64],"algorithm":"HKDF","what":"other","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"internal/handshake/token_protector.go","lines":[64,64],"algorithm":"SHA-256","what":"hash","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"internal/handshake/token_protector.go","lines":[69,69],"algorithm":"AES","what":"key","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"internal/handshake/token_protector.go","lines":[69,73],"algorithm":"AES-GCM","what":"other","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"internal/protocol/connection_id.go","lines":[48,48],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"internal/protocol/connection_id.go","lines":[68,68],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"internal/protocol/version.go","lines":[90,90],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"internal/utils/rand.go","lines":[14,14],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"internal/wire/transport_parameters.go","lines":[365,365],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"internal/wire/version_negotiation.go","lines":[39,39],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"packet_packer.go","lines":[164,164],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"path_manager.go","lines":[119,119],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"path_manager_outgoing.go","lines":[261,261],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"stateless_reset.go","lines":[24,24],"algorithm":"HMAC","what":"mac","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"stateless_reset.go","lines":[24,24],"algorithm":"SHA-256","what":"hash","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"stateless_reset.go","lines":[27,27],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"stateless_reset.go","lines":[28,28],"algorithm":"HMAC","what":"mac","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"stateless_reset.go","lines":[28,28],"algorithm":"SHA-256","what":"hash","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"transport.go","lines":[401,401],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"transport.go","lines":[661,661],"algorithm":"unknown","what":"other","verdict":"unreachable"},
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
{"component":"golang.org/x/crypto","file":"sha3/shake.go","lines":[51,51],"algorithm":"SHAKE128","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"sha3/shake.go","lines":[52,52],"algorithm":"SHAKE128","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"sha3/shake.go","lines":[63,63],"algorithm":"SHAKE256","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"sha3/shake.go","lines":[64,64],"algorithm":"SHAKE256","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/net","file":"http2/server.go","lines":[939,939],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"golang.org/x/net","file":"http2/transport.go","lines":[2661,2661],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"golang.org/x/net","file":"http2/transport.go","lines":[2750,2750],"algorithm":"unknown","what":"other","verdict":"unreachable"}
]}
```