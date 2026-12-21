The app's entry point is `app/index.js`. It calls only `liba.checksum`, and that calls `codec.checksum`, which is a plain XOR loop with no cryptography. Both cryptographic uses are in `cbench-deadfn-libb/codec.js`, and neither is reached.

- **Lines 3–5 (HMAC-SHA-256):** `crypto.createHmac('sha256', KEY)` is inside `sign`. `liba` exports `sign`, but the app never calls it, so this is unreachable.
- **Line 17 (SHA-1):** `crypto.createHash('sha1')` is inside `legacyDigest`. Nothing calls that function, not even `liba`, so this is unreachable.

I read the files directly and didn't run the app. The paths below are relative to the root of the `cbench-deadfn-libb` package.

```json
{"claims": [{"component": "cbench-deadfn-libb", "file": "codec.js", "lines": [4, 4], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}, {"component": "cbench-deadfn-libb", "file": "codec.js", "lines": [17, 17], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}]}
```

Correction: the line numbers in my summary above are wrong, and the JSON uses different ones. My `cat -n` output restarted its numbering for each file. `codec.js` therefore starts at line 1, with `createHmac` on line 4 and `createHash` on line 17 as in the JSON. The "Lines 3–5" and "Line 17" labels above are mistaken, and the JSON values (4 and 17) are the ones to use.