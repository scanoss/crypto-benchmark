The scanner inventory came back empty, and the sources of the third-party crates (`hmac` and `sha2`) are not on this machine. So the only cryptography I can show is in the local path crates, where the call chain is clear.

**Call chain, all reachable:** `main` calls `run`, which calls `cbench_depth3_liba::seal`. That calls `libb::seal`, which calls `libc::mac`.

**Reachable:** `libc/src/lib.rs` lines 7–9, in `mac`, compute an HMAC-SHA-256 over the input with a hardcoded key. Line 7 creates the `Hmac::<Sha256>` object from the key. Line 8 feeds in the data. Line 9 finalizes the MAC. I report it as one use, spanning lines 7–9.

**Unreachable:** I found no dependency cryptography that the application never calls. The internals of `hmac` 0.12.1 and `sha2` 0.10.8 were not available to inspect, so I report no uses inside them.

```json
{"claims": [{"component": "cbench-depth3-libc", "file": "src/lib.rs", "lines": [7, 9], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```