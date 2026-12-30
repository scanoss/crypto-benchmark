I found no cryptography in this application's dependencies, so there is nothing to mark reachable or unreachable. A search for dependency-origin findings returned zero results. The inventory summary also shows zero findings, zero files and no components, so the scanner recorded nothing for the project at all.

An empty inventory means the scanner detected no cryptographic calls. It does not prove that none exist. I did not check for gaps such as the dependencies not being resolved or vendored when the scan ran. I made no claims, because I did not see any use through a tool.

```json
{"claims": []}
```