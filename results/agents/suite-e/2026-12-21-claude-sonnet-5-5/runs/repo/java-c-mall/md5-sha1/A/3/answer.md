I found no uses of MD5 or SHA-1 in this repository's Java source. I searched all `.java` files, tests included, for MD5, SHA-1, `MessageDigest` and digest utilities, and none matched.

Other hash and crypto-related code that turned up:
- `OssServiceImpl.java` line 74 calls `ossClient.calculatePostSignature(...)`. That call does not name its algorithm in this code, so I can't say it uses SHA-1, and I did not report it.
- `UmsAdminServiceImpl.java` imports Spring's `PasswordEncoder`. It is an import only, and I did not check which encoder is wired in.

I could not run shell commands in this session, so the search used the Grep and Glob tools only.

```json
{"claims": []}
```