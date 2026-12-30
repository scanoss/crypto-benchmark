The application calls `liba.seal`, which calls `libb.seal`, which calls `libc.mac`. That function runs an HMAC-SHA256, so the one cryptographic use in the dependencies is reachable. I read the app's entry point and the three dependency files in `app/node_modules`. I found no other cryptographic calls in them.

The use is in `cbench-depth3-libc/index.js`, line 6: `crypto.createHmac('sha256', KEY).update(data).digest()`. It uses a hard-coded key.

```json
{"claims": [{"component": "cbench-depth3-libc", "file": "index.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```