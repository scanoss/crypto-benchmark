I found no MD5 or SHA-1 use in this repository.

The inventory has 56 findings, all in the project's own Rust code. Searches for MD5 and for SHA-1 both returned nothing. The only hash algorithm it reports is SHA-256, with 25 findings. It also reports HMAC-SHA256, a CSPRNG, and rustls and certificate setup calls. I looked at the 8 "other" findings, and none of them is MD5 or SHA-1.

I can't judge any use as safe or unsafe, because there are none to judge. This answer rests on the scanner's inventory, so a hash call it missed would not appear here.

```json
{"claims": []}
```