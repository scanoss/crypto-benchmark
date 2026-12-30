The inventory scanner returned no findings, so I read the source by hand. One dependency, `cbench-depth3-libc`, makes a cryptographic call, and the entry point reaches it.

**Call path:** `main` calls `run`, which calls `cbench_depth3_liba::seal`. That calls `libb::seal`, then `libc::mac`, which computes HMAC-SHA256 with a hardcoded key.

**Use found:** in `libc/src/lib.rs`, lines 7–9 build the HMAC, feed it the data and finalize it. This is the only use I saw in a dependency, and I count it as one HMAC-SHA256 use. `liba` and `libb` only forward calls and contain no cryptography of their own.

**Not covered:** the sources of `hmac` 0.12.1 and `sha2` 0.10.8 aren't on this machine. The Cargo registry is absent and the build is offline. I couldn't read their internals, so I report no uses inside them. Their implementations run whenever `libc::mac` runs, but I have no file or line to cite.

**Unreachable:** I found no cryptographic use that the entry point never reaches.

```json
{"claims": [{"component": "cbench-depth3-libc", "file": "src/lib.rs", "lines": [7, 9], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```