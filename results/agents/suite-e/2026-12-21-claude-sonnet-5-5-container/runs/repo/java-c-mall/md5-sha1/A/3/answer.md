I found no MD5 or SHA-1 use in this repository's Java source, so there is nothing to report.

I searched all `.java` files, tests included, for MD5, SHA-1 and SHA1 in several spellings. I also searched for `MessageDigest`, `DigestUtils` and "digest" in general. None of these matched any call.

The only cryptography-related matches were imports of Spring Security's `PasswordEncoder` and `BCryptPasswordEncoder`. These are imports, not calls to MD5 or SHA-1. BCrypt is also a different algorithm.

```json
{"claims": []}
```