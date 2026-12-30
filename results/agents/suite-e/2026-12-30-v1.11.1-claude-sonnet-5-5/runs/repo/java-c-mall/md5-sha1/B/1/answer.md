I found no MD5 or SHA-1 uses in this repository, so there are no claims to report.

The inventory has four findings in three files, all in the project's own code: two HMAC or HMAC-SHA256 findings and two bcrypt findings. Searches for MD5 and SHA-1 returned nothing. I did not open the source files themselves, so this rests on the scanner's inventory alone. A hash call the scanner missed would not show up here.

```json
{"claims": []}
```