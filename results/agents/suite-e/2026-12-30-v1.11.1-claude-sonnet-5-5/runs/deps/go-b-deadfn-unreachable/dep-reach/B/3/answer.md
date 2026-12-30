The inventory has no findings. The summary shows 0 findings and 0 files. A search of dependency-origin findings also returned nothing. The scanner reported no cryptographic uses in any dependency, so I can't name any as reachable or unreachable. I haven't seen any call, so I'm not reporting one.

This doesn't prove the dependencies contain no cryptography. It only means the scanner found none. The scan may have missed the dependencies, for example if they weren't vendored or resolved.

```json
{"claims": []}
```