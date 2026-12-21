I found no MD5 or SHA-1 use in this repository. I searched two ways:

- **Inventory:** it has no MD5 or SHA-1 findings.
- **Source:** a case-insensitive search of the `.rs` files for `md5`, `sha1`, `sha-1`, `Sha1` and `Md5` returned no matches.

So there is nothing to label "safe" or "unsafe". I didn't check dependency code, which is out of scope.

```json
{"claims": []}
```