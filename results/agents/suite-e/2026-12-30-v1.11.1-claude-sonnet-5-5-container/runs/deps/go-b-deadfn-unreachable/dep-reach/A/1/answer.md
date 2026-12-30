Main calls only liba.Checksum → libb.Checksum, which is a plain XOR. The crypto in libb sits in Sign and LegacyDigest, and neither is reachable. The `hmac.New` call is on line 34 and `sha256.New` is passed in the same call. The `sha1.Sum` call is on line 48.

The dependencies are the local modules liba and libb, whose go.mod files I didn't read. I report the paths relative to each dependency's root.

**Unreachable:**
- `libb/codec.go` line 34: HMAC with SHA-256 in `Sign`. `liba.Sign` calls it, but nothing calls `liba.Sign`.
- `libb/codec.go` line 34: the SHA-256 reference, passed to `hmac.New`. I've reported it as its own claim, which may count as a second use of the same call.
- `libb/codec.go` line 48: SHA-1 in `LegacyDigest`, which nothing calls.

**Reachable:** none. The only dependency code the entry point runs is the XOR checksum.

```json
{"claims": [
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [34, 34], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [48, 48], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```

I dropped the separate SHA-256 claim from the JSON, since it is part of the HMAC call on line 34.