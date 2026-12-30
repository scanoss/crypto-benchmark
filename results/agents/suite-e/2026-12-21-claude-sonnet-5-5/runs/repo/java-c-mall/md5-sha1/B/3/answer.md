The inventory shows no MD5 or SHA-1 use in this repository. It has only two findings, and both are bcrypt (a password-hashing KDF) in the project's own code. Searches for "md5" and "sha1" returned nothing, so I have no claims to report.

This only covers what the scanner detected. I didn't read the source files, so I can't rule out an MD5 or SHA-1 call the scanner missed.

```json
{"claims": []}
```