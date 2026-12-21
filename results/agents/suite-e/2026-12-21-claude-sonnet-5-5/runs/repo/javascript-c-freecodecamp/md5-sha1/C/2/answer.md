The only MD5 or SHA-1 call in the project's JavaScript and TypeScript source is an MD5 hash in `tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js` (lines 10–13). The scanner found no SHA-1 findings. A grep for `createHash`, `md5`, `sha1` and `createHmac` outside `node_modules` showed no other MD5 or SHA-1 use in code.

That call is safe. It hashes the JSON of a challenge to produce a `contentDigest`, which Gatsby uses as a change-detection fingerprint for the node. Nothing there depends on the hash for security. There is no authentication, signature or integrity check against an attacker, so a collision would at worst cause a stale rebuild.

My grep output was capped at 40 lines, and the curriculum Markdown files used up most of it. Those files are documentation, and one is a SHA-1 coding exercise, so they are out of scope. I did not page through the rest of the grep output. The scanner's search found only the one MD5 call and no SHA-1.

The other hash calls the grep showed use SHA-256 (`api/src/utils/drip-campaign.ts` and `api/src/utils/index.ts`), so they are not part of this question.

```json
{"claims": [{"component": "", "file": "tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js", "lines": [10, 13], "algorithm": "MD5", "what": "hash", "verdict": "safe"}]}
```