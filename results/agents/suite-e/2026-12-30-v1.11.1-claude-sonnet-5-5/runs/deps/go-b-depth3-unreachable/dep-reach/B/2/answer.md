The inventory has no findings. The summary shows 0 findings across 0 files, and a search of dependency-origin findings returned nothing. So I can't report any cryptographic use in the application's dependencies, whether reachable or unreachable. I haven't seen one through a tool.

This doesn't prove the dependencies contain no cryptography. It only means the scanner recorded none. The scan may have missed the dependencies, for example because they weren't resolved or vendored. If you expect crypto there, check that the scan covered them.

```json
{"claims": []}
```